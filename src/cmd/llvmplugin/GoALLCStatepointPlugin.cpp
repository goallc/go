// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "GoALLCPreCodeGen.h"
#include "GoALLCCPUFeatures.h"
#include "GoALLCPGO.h"
#include "GoALLCStatepoints.h"
#include "GoALLCWriteBarriers.h"
#include "llvm-c/Core.h"
#include "llvm-c/Error.h"
#include "llvm-c/TargetMachine.h"
#include "llvm/ADT/DenseSet.h"
#include "llvm/ADT/SmallVector.h"
#include "llvm/Analysis/AssumptionCache.h"
#include "llvm/CodeGen/StackProtector.h"
#include "llvm/CodeGen/TargetPassConfig.h"
#include "llvm/Config/llvm-config.h"
#include "llvm/IR/DebugInfoMetadata.h"
#include "llvm/IR/InlineAsm.h"
#include "llvm/IR/InstIterator.h"
#include "llvm/IR/IntrinsicInst.h"
#include "llvm/IR/LLVMContext.h"
#include "llvm/IR/Module.h"
#include "llvm/Pass.h"
#include "llvm/Passes/PassBuilder.h"
#include "llvm/Plugins/PassPlugin.h"
#include "llvm/Support/CBindingWrapping.h"
#include "llvm/Support/CommandLine.h"
#include "llvm/Support/Error.h"
#include "llvm/Support/ErrorHandling.h"
#include "llvm/Support/raw_ostream.h"
#include "llvm/Target/RegisterTargetPassConfigCallback.h"
#include "llvm/Target/TargetMachine.h"

using namespace llvm;

Pass *createGoALLCInlineAnchorPass();
void linkGoALLCStackMapPrinter();
void linkGoALLCAsyncPreemption();

namespace {

cl::opt<bool> ReportInvocation(
    "goallc-pass-plugin-report", cl::Hidden,
    cl::desc("Report invocation of the GoALLC pre-codegen plugin"),
    cl::init(false));

cl::opt<bool>
    EmitIR("goallc-pass-plugin-emit-ir", cl::Hidden,
           cl::desc("Emit IR after the GoALLC pre-codegen pipeline and stop"),
           cl::init(false));

void registerGoALLCTargetPasses();

struct ConfigureWriteBarrierRecordsPass
    : PassInfoMixin<ConfigureWriteBarrierRecordsPass> {
  PreservedAnalyses run(Module &M, ModuleAnalysisManager &) {
    goallc::configureWriteBarrierRecords(M);
    return PreservedAnalyses::none();
  }
};

struct LowerWriteBarrierRecordsPass : PassInfoMixin<LowerWriteBarrierRecordsPass> {
  PreservedAnalyses run(Module &M, ModuleAnalysisManager &) {
    goallc::lowerWriteBarrierRecords(M);
    return PreservedAnalyses::none();
  }
};

void registerGoALLCPassBuilderCallbacks(PassBuilder &PB) {
  PB.registerPipelineParsingCallback(
      [](StringRef Name, ModulePassManager &MPM,
         ArrayRef<PassBuilder::PipelineElement>) {
        if (Name == "goallc-adapt-pgo-data") {
          MPM.addPass(goallc::AdaptPGODataPass());
          return true;
        }
        if (Name == "goallc-write-barriers") {
          MPM.addPass(LowerWriteBarrierRecordsPass());
          return true;
        }
        if (Name == "goallc-cpu-features") {
          MPM.addPass(ConfigureWriteBarrierRecordsPass());
          MPM.addPass(goallc::CPUFeaturesPass());
          return true;
        }
        if (Name == "goallc-finalize-cpu-features") {
          MPM.addPass(goallc::CPUFeaturesFinalizePass());
          return true;
        }
        return false;
      });
}

bool runPreCodeGenCallback(Module &M, TargetMachine &TM, CodeGenFileType,
                           raw_pwrite_stream &) {
  // A dynamically loaded plugin runs its static constructors immediately
  // before this callback. A plugin linked into compile, however, may run them
  // before LLVM has initialized its callback registry. Register lazily from
  // the common callback so both linkage modes observe the same lifetime.
  registerGoALLCTargetPasses();

  goallc::lowerWriteBarrierRecords(M);

  if (Error Err = goallc::runEarlyIRPipeline(M)) {
    M.getContext().emitError(toString(std::move(Err)));
    return true;
  }

  if (Error Err = goallc::prepareStatepointModule(M)) {
    M.getContext().emitError(toString(std::move(Err)));
    return true;
  }

  // Prepare byval initializers once for both production and IR emission,
  // before standard codegen can expand nonzero/dynamic memsets into loops.
  // Production still computes root liveness in GoALLCPreISelPass after that
  // standard IR preparation; it does not repeat byval preparation there.
  if (TM.getOptLevel() != CodeGenOptLevel::None)
    for (Function &F : M)
      goallc::prepareByValCallArguments(F);

  if (!EmitIR)
    return false;

  // Full statepoint rewriting here is an IR-emission test facility.
  if (Error Err = goallc::runPreCodeGenPipeline(M, TM)) {
    M.getContext().emitError(toString(std::move(Err)));
    return true;
  }

  if (ReportInvocation)
    errs() << "GoALLCStatepoints: ran pre-codegen pipeline for "
           << M.getModuleIdentifier() << '\n';
  if (EmitIR) {
    M.print(errs(), nullptr);
    return true;
  }
  return false;
}

// Go 1.28 requires a breakpoint even for a reachable call whose inline
// body was folded away. Reuse surviving locations where possible and leave
// a single machine nop at each otherwise empty call site.
static void materializeInlineMarks(Function &F) {
  if (!F.getSubprogram())
    return;
  using Edge = std::pair<const DILocation *, const DISubprogram *>;
  DenseSet<Edge> Live;
  SmallVector<CallInst *, 8> Marks;
  for (Instruction &I : instructions(F)) {
    if (auto *II = dyn_cast<IntrinsicInst>(&I)) {
      if (II->getIntrinsicID() == Intrinsic::sideeffect &&
          I.getMetadata("goallc.inline.mark"))
        Marks.push_back(II);
      continue;
    }
    if (isa<PHINode, AllocaInst, CastInst, GetElementPtrInst>(I))
      continue;
    for (auto *Loc = I.getDebugLoc().get(); Loc && Loc->getInlinedAt();
         Loc = Loc->getInlinedAt())
      Live.insert({Loc->getInlinedAt(), Loc->getScope()->getSubprogram()});
  }
  for (CallInst *Mark : Marks) {
    auto *Loc = Mark->getDebugLoc().get();
    if (!Loc || !Loc->getInlinedAt() ||
        !Live.insert({Loc->getInlinedAt(), Loc->getScope()->getSubprogram()})
             .second) {
      Mark->eraseFromParent();
      continue;
    }
    // If adjacent calls of the same callee were coalesced, preserve
    // the body line from the surviving shallower instance. Otherwise
    // the nop would mask the edge from the late inline anchor pass and
    // attribute the caller's line to the callee in runtime.Callers.
    if (auto *Next = Mark->getNextNode()) {
      auto *Body = Next->getDebugLoc().get();
      auto *Site = Loc->getInlinedAt();
      if (Body && Body->getInlinedAt() && Site->getInlinedAt() &&
          Body->getInlinedAt()->getInlinedAt() ==
              Site->getInlinedAt()->getInlinedAt() &&
          Body->getScope()->getSubprogram() == Loc->getScope()->getSubprogram())
        Mark->setDebugLoc(DebugLoc(DILocation::get(
            F.getContext(), Body->getLine(), Body->getColumn(),
            Body->getScope(), Site, /*ImplicitCode=*/true,
            Body->getAtomGroup(), Body->getAtomRank())));
    }
    auto *Ty = Mark->getFunctionType();
    Mark->setCalledFunction(Ty, InlineAsm::get(Ty, "nop", "", true));
    Mark->setMetadata("goallc.inline.mark", nullptr);
    Mark->addFnAttr(Attribute::get(F.getContext(), "gc-leaf-function"));
  }
}

class GoALLCPreISelPass final : public FunctionPass {
public:
  static char ID;

  GoALLCPreISelPass() : FunctionPass(ID) {}
  explicit GoALLCPreISelPass(TargetMachine &TM) : FunctionPass(ID), TM(&TM) {}

  bool runOnFunction(Function &F) override {
    assert(TM && "GoALLC pre-isel pass requires a target machine");
    if (TM->getTargetTriple().isOSBinFormatGoObj())
      materializeInlineMarks(F);
    if (Error Err = goallc::rewriteStatepoints(F, *TM)) {
      std::string Message = toString(std::move(Err));
      F.getContext().emitError(Message);
      // Validation can fail after canonicalization has already changed local
      // IR, so conservatively invalidate analyses even though code generation
      // will stop on the emitted diagnostic.
      return true;
    }
    if (ReportInvocation)
      errs() << "GoALLCStatepoints: ran late pre-isel pipeline for "
             << F.getName() << '\n';
    return true;
  }

  void getAnalysisUsage(AnalysisUsage &AU) const override {
    // rewriteStatepoints changes both instructions and the CFG. Let the legacy
    // pass manager invalidate and rebuild CFG-dependent analyses before
    // instruction selection instead of carrying pre-rewrite DT/AA state across
    // this pass. The rewrite does not add or remove assumptions, and its
    // temporary allocas are promoted before returning, so the already-computed
    // stack-protector layout remains valid.
    AU.addPreserved<AssumptionCacheTracker>();
    AU.addPreserved<StackProtector>();
  }

  StringRef getPassName() const override { return "GoALLC late statepoints"; }

private:
  TargetMachine *TM = nullptr;
};

char GoALLCPreISelPass::ID = 0;
static RegisterPass<GoALLCPreISelPass>
    RegisterGoALLCPreISelPass("goallc-late-statepoints",
                              "GoALLC late statepoints", false, false);

void registerGoALLCTargetPasses() {
  static RegisterTargetPassConfigCallback Registration(
      [](TargetMachine &TM, PassManagerBase &, TargetPassConfig *TPC) {
        if (!TPC)
          return;

        TPC->addPreISelPass(
            [TMPtr = &TM]() { return new GoALLCPreISelPass(*TMPtr); });
        if (TM.getTargetTriple().isOSBinFormatGoObj())
          TPC->addPreBranchRelaxationPass(
              []() { return createGoALLCInlineAnchorPass(); });
      });
  (void)Registration;
}

} // namespace

extern "C" LLVMErrorRef LLVMGoALLCRunEarlyIR(LLVMModuleRef ModuleRef) {
  Module &M = *unwrap(ModuleRef);
  goallc::configureWriteBarrierRecords(M);
  if (Error Err = goallc::runEarlyIRPipeline(M)) {
    std::string Message = toString(std::move(Err));
    return LLVMCreateStringError(Message.c_str());
  }
  return LLVMErrorSuccess;
}

extern "C" LLVMErrorRef
LLVMGoALLCRunPreCodeGen(LLVMModuleRef ModuleRef,
                        LLVMTargetMachineRef TargetMachineRef,
                        LLVMCodeGenFileType FileType) {
  linkGoALLCStackMapPrinter();
  linkGoALLCAsyncPreemption();
  SmallVector<char, 0> CallbackOutput;
  raw_svector_ostream OS(CallbackOutput);
  Module &M = *unwrap(ModuleRef);
  TargetMachine &TM = *reinterpret_cast<TargetMachine *>(TargetMachineRef);
  if (runPreCodeGenCallback(M, TM, static_cast<CodeGenFileType>(FileType), OS))
    return LLVMCreateStringError(
        "linked GoALLC plugin stopped the in-process code-generation pipeline");
  return LLVMErrorSuccess;
}

extern "C" LLVM_ATTRIBUTE_WEAK ::llvm::PassPluginLibraryInfo
llvmGetPassPluginInfo() {
  return {LLVM_PLUGIN_API_VERSION, "GoALLCStatepoints", LLVM_VERSION_STRING,
          registerGoALLCPassBuilderCallbacks, runPreCodeGenCallback};
}
