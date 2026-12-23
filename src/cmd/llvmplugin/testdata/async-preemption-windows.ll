target triple = "x86_64-pc-windows-goobj"

declare goabi0 void @"runtime.morestack_noctxt<builtin.249><ABI0>"()
declare goabi0 void @"probe.asm<ABI0>"()
declare i64 @llvm.read_register.i64(metadata)

define goabiinternal i64 @windows_g_reload() gc "goallc" {
entry:
  call goabi0 void @"probe.asm<ABI0>"()
  %g = call i64 @llvm.read_register.i64(metadata !0)
  ret i64 %g
}

!0 = !{!"r14"}

!goobj.config = !{!1}
!1 = !{!"", !"probe", !"0", !"0", !"0123456789abcdef"}
!2 = !{}
!llvm.module.flags = !{!3}
!3 = !{i32 1, !"goobj.abi", !4}
!4 = !{!"goallc.goobj.go1.28", !"windows", !"amd64", !"go1.28rc1", !"GOAMD64", !"v1", !"0", !2}

; The five static TLS loads (7+9+4+7+4 bytes) form one unsafe interval.
; The call and the ordinary body must remain safe.
; OBJVIEW-LABEL: "name": "windows_g_reload"
; OBJVIEW: "kind": "unsafe_point"
; OBJVIEW: "start": 0
; OBJVIEW-NEXT: "end": 6
; OBJVIEW-NEXT: "value": -2
; OBJVIEW: "start": 6
; OBJVIEW-NEXT: "end": 15
; OBJVIEW-NEXT: "value": -1
; OBJVIEW: "start": 15
; OBJVIEW-NEXT: "end": 46
; OBJVIEW-NEXT: "value": -2
; OBJVIEW: "start": 46
; OBJVIEW-NEXT: "end": 50
; OBJVIEW-NEXT: "value": -1
