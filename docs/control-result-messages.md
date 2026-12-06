# 控制回执错误说明（0.8.1）

Python、Go、PHP、Swift、Kotlin、ArkTS 的奇瑞 CommandResult（Go 为 Result）新增 message 字段（Go 为 Message）。DTSP 从已匹配 VIN 和请求序号的回执中读取字符串 codeMsg，例如“车内有钥匙，无法远控”。原有 status、结果码及 reasons 不变；成功与异步回执也保留服务端说明。空值、缺失或非字符串返回空字符串，不用其他协议的码表猜测。

这是新增的可选构造参数，原调用方式继续有效。Python dataclass 序列化、Go JSON、PHP jsonSerialize 新增 message 键；严格校验 JSON 字段集合的调用方需允许该键。Swift、Kotlin、ArkTS 可直接读取 .message。NTSP 旧回执解析保持不变，message 默认为空；智云保持现有回执 message 与错误规范化 API。

Python 示例：

```python
result = client.command_result(ticket)
if result.status == 'failed':
    print(result.message or f'车控失败，结果码 {result.result_code}')
```

Swift：result.message；Go：result.Message；PHP：$result->message；Kotlin/ArkTS：result.message。说明为空不代表成功，仍按 status 判断。返回受理票据只说明已受理；网络不确定时不得自动重发。

## 本轮实车核对

奇瑞 DTSP 车辆测试中，启动失败回执为 result=1、codeList=[{code:12}]、codeMsg=“车内有钥匙，无法远控”。处理钥匙条件后，15分钟发动机启动、24℃空调开启、空调关闭和独立发动机停止均取得 result=0 回执，并以随后车况核对开关变化。本次关闭空调时也观察到发动机关闭；这是一辆车的一次结果，不保证所有车型同样联动。

首次5分钟启动未成功，不能据此确认该车型支持5分钟。未重新实测其他车型及NTSP执行行为。此次改动只补充说明，不改控制参数、执行条件、重发策略或自动联动行为。

离线测试覆盖中文说明、缺失/非字符串说明、原始原因保留、成功回执默认值、VIN不匹配。测试只使用合成账号和车辆。
