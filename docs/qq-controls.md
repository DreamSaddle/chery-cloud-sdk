# 奇瑞QQ车控

预约充电查询、设置、开关及实验性立即充电启停另见 [QQ充电接口](qq-charging.md)。

QQ3 已完成本人授权的实车核对：锁车、解锁、车窗全开/关闭/留缝、空调开关。测试包括服务端执行回执和用户观察；其他车辆仍由服务端权限和实际配置决定。

## 调用

先使用 [QQ短信登录](qq-login.md)，通过 [QQ车辆列表](qq-vehicles.md)取得`vinCode`，或传入调用方已知、当前账号有权使用的完整 VIN。车主账号列表已验证，授权账号仍可能为空。控制直接走 NTSP，不会注册车辆、修改平台或增加授权。普通奇瑞/智云车控接口保持原行为。

| SDK | 提交接口 |
| --- | --- |
| Python | `client.qq_control(vin, action)` |
| Go | `client.QQControl(ctx, vin, action)` |
| PHP | `$client->qqControl($vin, $action)` |
| Swift | `try await client.qqControl(vin: vin, action: action)` |
| Kotlin | `client.qqControl(vin, action)` |
| ArkTS | `await client.qqControl(vin, action)` |

| action | 行为 |
| --- | --- |
| `lock` | 锁车 |
| `unlock` | 解锁 |
| `window_open` | 全开车窗 |
| `window_close` | 关闭车窗 |
| `window_vent` | 车窗留缝 |
| `air_on` | 开空调，25℃、5分钟 |
| `air_off` | 关闭空调 |

空调参数固定为本次实测值。其他动作、任意路径或原始参数不接受。鸣笛闪灯实测返回 A08980「无操作权限」，因此不放入本接口；权限列表包含节点也不能保证可执行。尾门等其他控制未测试。

```python
ticket = client.qq_control(vin, "window_close")
result = client.wait_for_command(ticket)
if result.succeeded:
    print("服务端返回成功回执")
else:
    print(result.result_code, result.reasons)
```

返回原有 CommandTicket / Ticket，可用各 SDK 现有的回执查询或等待方法处理。提交成功仅表示受理；回执超时或传输不确定时不自动重发控制。错误码和执行失败原因沿用现有 SDK 类型。车窗特殊结果码5沿用现有解析规则，本次已由用户确认实际动作正常。

车辆启动时，四项测试均曾被拒绝，原因码95「车辆已启动，无法执行」；关闭车辆电源后通过。调用方应展示执行失败原因。SDK 不自动关闭车辆电源，也不会自动补发相反动作；例如开启空调后，需调用方明确关闭或等待设定时长结束。

## 验证范围

Python 的登录、自动换票、车况、权限及七个控制动作已联网测试，实车动作由用户确认。六端接口通过请求合同测试和构建检查；不表示六个平台均完成实机车控测试。测试账号、真实VIN、token、抓包文件和钥匙材料不进入源码包。
