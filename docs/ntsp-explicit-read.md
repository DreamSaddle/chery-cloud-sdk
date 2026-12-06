# 显式 VIN 的 NTSP 只读入口

某些已授权车辆可通过 NTSP 读取车况，却没有出现在当前 App 的车辆列表中。新增入口允许调用方明确提供本人的已授权 VIN，不依赖该列表。服务端仍使用现有 NTSP 令牌和车辆权限鉴权；本功能不注册车辆、不签发授权，也不提供显式 VIN 的车控入口。

## 接口

| 语言 | 车况 | 白名单内只读请求 |
| --- | --- | --- |
| Python | `read_ntsp_state(vin)` | `query_ntsp_vehicle(vin, path, params=None)` |
| Go | `ReadNTSPState(ctx, vin)` | `QueryNTSPVehicle(ctx, vin, path, params)` |
| PHP | `readNtspState(vin)` | `queryNtspVehicle(vin, path, params=[])` |
| Swift | `readNtspState(vin:)` | `queryNtspVehicle(vin:path:params:)` |
| Kotlin | `readNtspState(vin)` | `queryNtspVehicle(vin, path, params)` |
| ArkTS | `readNtspState(vin)` | `queryNtspVehicle(vin, path, params)` |

VIN 必须是17位大写字符，排除 I/O/Q。路径必须来自 SDK 原有的 NTSP 只读白名单；请求参数中的 VIN 不得与显式 VIN 冲突。车况方法校验返回 VIN，并沿用各语言现有车况返回类型。业务拒绝原样作为错误返回，不推断为车辆不支持。

Python：

```python
# 先恢复或建立具有该车辆权限的 NTSP 会话。
client.restore()
state = client.read_ntsp_state(vin)
charge = client.query_ntsp_vehicle(vin, "/asd/v1/vehicle/charge")
```

Swift：

```swift
// 先通过已有会话导入或登录流程取得 NTSP 会话。
let state = try await client.readNtspState(vin: vin)
let charge = try await client.queryNtspVehicle(
    vin: vin, path: "/asd/v1/vehicle/charge")
```

读取权限时仍需传入服务要求的车型和角色元数据，不能仅凭 VIN 可靠推断它们：

```python
permissions = client.query_ntsp_vehicle(
    vin, "/asd/v1/baseData/vehicle/permissions",
    {"vehicleTypeId": vehicle_type_id, "authType": auth_methods},
)
```

## 验证与限制

经本人授权的 QQ3 实测中，官方车况、充电、行程开关和权限请求均与现有 SDK 的 NTSP 签名算法匹配；既有奇瑞 NTSP 会话读取该车的车况、权限成功。公开车况入口另做联网验证。其余语言使用合成请求和边界测试验证封装一致性，不代表都完成了实车测试。

### 使用 QQ 登录态换取 NTSP 会话

另经本人授权验证，QQ 的账号 token 可通过现有 BFF `web/chery/car-service/v2/car-appsdk/getTspSdkToken` 换取 NTSP 会话。Python 新客户端只导入 QQ 账号 token、没有预置 SDK token，调用公开车况方法时，实际完成了换票、读取 QQ3 两次请求；没有使用旧奇瑞登录态或抓包中的 NTSP token。

```python
from chery_vehicle_sdk import CheryClient, MemoryStore, Session

# token、phone、device_id 来自调用方正常完成的 QQ 登录；不要写死或公开。
store = MemoryStore()
store.save(Session(
    phone=phone, device_id=device_id,
    app={"accessToken": qq_login_token},
).to_cache())
with CheryClient(store=store) as client:
    client.restore()
    state = client.read_ntsp_state(vin)  # SDK token 为空时自动通过 BFF 换票。
```

六端另提供[QQ图片验证码及短信登录接口](qq-login.md)，可直接建立上述账号会话。QQ密码登录和专属刷新令牌逻辑尚未提供；QQ账号token失效时需重新完成QQ登录，不要给旧奇瑞刷新接口填入未经验证的QQ refreshToken。上例并未把QQ账号token直接作为NTSP token，二者由服务端换票区分。

这仍不等于完整支持奇瑞QQ协议：[QQ专用车辆列表](qq-vehicles.md)已在车主账号实测可发现QQ3，但授权账号可能为空，车型配置自动加载尚未完成。本次 BFF 车辆列表未包含该QQ3；现有 `state`、普通车辆列表和车控方法保持原来的车辆选择规则，应从QQ专用列表取得`vinCode`再调用QQ相关接口。也不能仅凭单个账号实测保证所有QQ账号都可换票。

权限树中的功能节点也不保证具体接口可用：本次行程明细曾返回 `A00088`（用户和车辆无绑定关系），即使车况、权限查询成功。必须保留具体业务错误。
