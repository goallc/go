target triple = "x86_64-unknown-linux-gnu"
@runtime.goallcCPUFeatures = external global i64
declare void @p.map.init.0()

; CHECK-LABEL: define void @p.init(
; CHECK-NOT: !goobj.weak_calls
; CHECK-LABEL: define internal void @"p.init<goallc.fmv.baseline>"(
; CHECK-SAME: !goobj.symbol.flags ![[INIT:[0-9]+]]
; CHECK: call void @p.map.init.0()
; CHECK-LABEL: define internal void @"p.init<goallc.fmv.popcnt>"(
; CHECK-SAME: !goobj.symbol.flags ![[INIT]]
; CHECK: call void @p.map.init.0()
; CHECK-LABEL: define internal void @"p.init<goallc.fmv.resolve>"(
; CHECK-NOT: !goobj.weak_calls
; CHECK: ![[INIT]] = !{i32 0, i32 8}

define void @p.init() #0 !goobj.symbol.flags !1 !goobj.weak_calls !2 {
  call void @p.map.init.0()
  ret void
}

attributes #0 = { "goallc.cpu.multiversion"="x86.popcnt" "target-cpu"="x86-64" }
!goallc.cpu.config = !{!0}
!0 = !{!"goallc.cpu.v1", !"amd64", !"v1"}
!1 = !{i32 0, i32 8}
!2 = !{ptr @p.map.init.0}
