# QQ车辆自动发现

车主账号已实测通过QQ专用接口 `GET /iapp/appUserCar/v2/myCarList` 获取本次QQ3，无需用户手工输入VIN。请求使用当前QQ账号token的 `Authorization2`，不使用NTSP token，也不发送车控密码。

同一车辆的授权账号在该接口返回空数组；因此当前结论是**车主账号可自动发现，授权账号仍可能需要显式VIN**。不能把空列表理解成授权已失效，因为此前授权账号通过已知VIN仍可查询及控车。

| SDK | 方法 |
| --- | --- |
| Python | `client.qq_vehicles()` |
| Go | `client.QQVehicles(ctx)` |
| PHP | `$client->qqVehicles()` |
| Swift | `try await client.qqVehicles()` |
| Kotlin / ArkTS | `client.qqVehicles()` |

返回QQ原始车辆记录数组，VIN字段为 `vinCode`，另有 `carName`、`carModel`、`isDefault` 等服务端字段。不会伪造 `platform`、将 `carType` 当作NTSP平台，或合并旧奇瑞车辆列表。每条记录的VIN须通过格式校验；接口失败不回退到缓存或其他账号车辆。

```python
cars = client.qq_vehicles()
if len(cars) != 1:
    # 空列表可提示录入已授权VIN；多辆车应让用户选择。
    raise RuntimeError("请选择车辆或提供已授权VIN")
vin = cars[0]["vinCode"]
state = client.read_ntsp_state(vin)
# 只有用户明确触发控制时才调用：
# ticket = client.qq_control(vin, "lock")
```

列表查询成功不等于所有车控均获授权。VIN被发现后仍由NTSP服务端逐项判断权限，不能绕过A08980等拒绝结果。SDK不自动选择多车账户中的第一辆，也不会在查询时发出控制。

对照结论：车主账号带/不带 `X-App-Configs: 64,67,68,69` 均返回同一辆QQ3；授权账号两种情况均为空。此次成功不能归因于该配置头。此前BFF `car-manage/list` 仍未包含该QQ3，应使用本QQ专用列表。
