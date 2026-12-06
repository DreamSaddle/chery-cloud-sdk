# 奇瑞QQ预约充电与充电启停

预约查询和修改已在QQ3车主账号上验证：原计划23:50至次日09:00，修改为23:55、545分钟，执行回执成功，读回时间、重复日期和开关一致。尚未验证实际到点充电、关闭总开关和停用单条计划。随后使用同一车主账号尝试立即开始充电，被服务端以 A08980「无操作权限」拒绝；停止充电未测试。

## 接口

| SDK | 查询 | 设置单条计划 | 立即充电启停 |
| --- | --- | --- | --- |
| Python | `qq_charge_schedule(vin)` | `set_qq_charge_schedule(vin, start, end, weekdays, enabled=True, plan_enabled=True)` | `control_qq_charging(vin, enabled, allow_unverified=True)` |
| Go | `QQChargeSchedule(ctx, vin)` | `SetQQChargeSchedule(ctx, vin, start, end, weekdays, enabled, planEnabled)` | `ControlQQCharging(ctx, vin, enabled, true)` |
| PHP | `qqChargeSchedule($vin)` | `setQQChargeSchedule($vin, $start, $end, $weekdays, $enabled, $planEnabled)` | `controlQQCharging($vin, $enabled, true)` |
| Swift | `qqChargeSchedule(vin:)` | `setQQChargeSchedule(vin:start:end:weekdays:enabled:planEnabled:)` | `controlQQCharging(vin:enabled:allowUnverified: true)` |
| Kotlin / ArkTS | `qqChargeSchedule(vin)` | `setQQChargeSchedule(vin, start, end, weekdays, enabled, planEnabled)` | `controlQQCharging(vin, enabled, true)` |

先完成QQ登录，VIN须属于当前账号已授权车辆。查询只读，原样返回服务端计划；查询结果中的计划ID和创建时间仅用于展示，不直接作为设置参数回传。

设置接口**用传入的一条计划替换预约内容**，不会读取、合并或保留其他计划，也不会自动保留额外的目标SOC等参数。适用于本次验证的单条时间预约场景；多计划和目标SOC暂不封装。修改前可先查询，确认调用方确实需要替换。

- `start`、`end`：严格24小时制`HH:mm`；结束时间早于开始时间时视为次日，时长以分钟计算。相同时间有全天/零时长歧义，因此拒绝。
- `weekdays`：非空、不重复的协议整数1至7；每天为`[1,2,3,4,5,6,7]`。本次仅实测每天重复，单独星期映射未实测。
- `enabled`：预约总开关，true开启，false关闭。
- `planEnabled` / `plan_enabled`：单条计划开关；关闭时仍提交时间和重复日期，保留计划。
- 不提供删除、空计划清空、自动开关或立即充电联动。关闭预约不等于停止正在进行的充电。

```python
before = client.qq_charge_schedule(vin)
# 替换为每天23:55至次日09:00，开启总开关和本条计划。
ticket = client.set_qq_charge_schedule(
    vin, "23:55", "09:00", [1,2,3,4,5,6,7],
    enabled=True, plan_enabled=True,
)
result = client.wait_for_command(ticket)
after = client.qq_charge_schedule(vin)
```

关闭总开关时，使用调用方希望保留的同一组时间和日期，并传`enabled=False`。单独停用计划使用`plan_enabled=False`。这些开关分支已通过离线请求测试，尚未实车验证。

## 立即开始或停止充电

该接口独立于预约，使用`chargeStartStopControl`，`controlType`为字符串`1`（开始）或`0`（停止）。本车主账号的开始请求实测返回 A08980，因此不能视为QQ3可用功能。接口默认拒绝，只有显式传入实验选项才发送一次请求；启用该选项不增加服务端权限。

```python
# 实验功能：确认已插枪、车辆和充电设备允许远程操作后，由调用方明确触发。
ticket = client.control_qq_charging(vin, True, allow_unverified=True)
result = client.wait_for_command(ticket)
# False 为立即停止；不会自动取消预约。
```

所有写入返回原有命令票据，提交受理不能代替执行回执；超时不自动重发。设置接口不会自动读回，调用方应在取得回执后显式查询确认。删除预约语义未确认，不用关闭或清空操作冒充删除。
