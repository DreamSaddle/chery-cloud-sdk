# STSP 实验控制

新增的解锁、发动机启停、尾门、车窗及下述原始指令入口均未实车验证。平台 2 的常规车控使用原 STSP 协议，不会回落到 NTSP 或 DTSP。车型硬件与服务端授权仍决定指令是否可用。

已有 API 的动作映射：

| 动作 | STSP command |
|---|---|
| lock / unlock | Fortification，字符串 0 / 1 |
| engine_start / engine_stop，或 engine controlType 1 / 0 | StartVehicle，数值 1 / 2 |
| tailgate open / close | TRUNK_DOOR，数值 1 / 2 |
| back_lock_control | TRUNK_DOOR，数值 1 |
| window_close / window_vent | WINDOW_ALL，数值 2 / 1 |
| window_open | WinSkylight，四个车窗 extCmd 的 value 均为 2 |

发动机动作与整车启动、整车上下电不同。时长参数不发送到 STSP。单窗控制、天窗及其他动作可使用原始实验入口；SDK 不推断指令和实车能力。

```go
ticket, err := client.SubmitSTSPExperimental(ctx, vin,
    map[string]any{"code": "REMOTE_START_UP", "value": 0}, "KX65EV", "")
```

这是单向整车远程启动，不提供推测的相反指令。`POWER_ON_OFF` 的数值 `1` / `2` 表示上下电，不能命名为发动机关闭。原 `FindCar` mapper 的输入 state 1 / 2 / 3 分别编码为 value 2 / 1 / 0；尚未证明它与 NTSP 寻车枚举语义相同，因此只可显式使用原始指令。

原始入口必须传选定的完整 VIN，且车辆列表确认 platform=2。`modelCode` 空字符串默认 `KX65EV`，`pcode` 默认使用调用方传入值（通常空字符串）；两者不代表车型验证或密码豁免。请求外层 userId、vin 和端点固定，调用者只能提供 command。command 必须有非空 code；value 和额外安全字段（如 preOutTime）只能是 JSON 标量；extCmd 可递归嵌套对象数组，最多深度 8、总计 128 对象、每组 32 个、JSON 64 KiB。

所有提交只发送一次。受理返回 platform=2 票据；使用 `CommandResult` / `WaitForCommand` 查询匹配 sendId 的回执。超时或未知提交保留 `CommandUncertainError`，不得自动重新提交。服务端成功回执也不等于现场动作已观察。
