# 捷途 STSP 查询适配

本次参考提供的 `StspClient.java` 与 `Crypto.java`。提供者已确认该 Java 实现实际取得车辆状态；SDK 移植完成离线验证，尚未使用新登录态独立联网验收。从 v0.16.0 起，Python、Go、PHP、Swift、Kotlin 与 ArkTS 六端同步提供这组查询接口。

## 配置与签名

Java 与原有 STSP 基础算法相同：明文 JSON 参与签名，之后替换为加密 body；签名为 SHA256 原始摘要 → Base64 → 大写；AES 会话钥匙来自 MD5 小写十六进制字符串第8–23字符的 ASCII 字节。

默认直接读取现有 `stsp_defaults.json`。新增客户端独立使用捷途 `tenantId / channelCode / channel_code / X-BIZ-BRAND`，不改原奇瑞客户端或配置里的 `brand`。

本兼容配置遵循新 Java 的纯路径 `apiCode`。历史官方 iOS 抓包的另一套 AppId 和带主机端口的签名路径不定义本配置；不据此声称恢复了官方 iOS 私有参数，也不要求两者逐字一致才接入已实测 Java 配置。

原始 `Crypto.java` 已编译执行 ASCII、中文、嵌套 JSON 三组签名、密钥派生、AES加密与解密，共12项跨语言比较，一致。合成数据为 `protocol/jetour_stsp_vectors.json`，不含真实账号或车辆资料。

## 六端入口

| 平台 | 客户端 | SDK会话 | 只读方法 |
|---|---|---|---|
| Python | `JetourSTSPClient` | `sdk_auth()` | `vehicles()` / `state(vin)` / `permissions(vin)` |
| Go | `NewJetourSTSPClient` | `Authenticate(ctx)` | `Vehicles(ctx)` / `State(ctx,vin)` / `Permissions(ctx,vin)` |
| PHP | `JetourStspClient` | `authenticate()` | `vehicles()` / `state($vin)` / `permissions($vin)` |
| Swift | `JetourSTSPClient` | `sdkAuth()` | `vehicles()` / `state(vin:)` / `permissions(vin:)` |
| Kotlin | `JetourSTSPClient` | `sdkAuth()` | `vehicles()` / `state(vin)` / `permissions(vin)` |
| Harmony | `JetourSTSPClient` | `authenticate()` | `vehicles()` / `state(vin)` / `permissions(vin)` |

输入为已有捷途 **SDK token** 与应用稳定保存的设备ID；App业务 `accessToken` 不能替代 SDK token。构造不联网，首次读取先建 SDKauth 会话。SDKauth对外只返回用户ID，不返回AES材料。token或设备ID变化时调用 `updateCredentials / update_credentials` 清除旧会话。

Kotlin使用 `JetourSTSPClient.bundled(context,sdkToken,deviceId)` 或传入 `Config`，从 Android assets读取配置。Swift默认读取Package资源。Go/PHP默认读取各包配置；鸿蒙传入已有 `Config.stsp / StspConfig`。所有端支持注入测试传输层；传输层不得盲重试POST。

```python
from chery_vehicle_sdk import JetourSTSPClient

# 三个变量来自宿主自己的登录、设备存储和用户选车。
with JetourSTSPClient(sdk_token=sdk_token, device_id=stable_device_id) as client:
    vehicles = client.vehicles()
    state = client.state(selected_vin)
    functions = client.permissions(selected_vin)
    print({"lock": state["doorLock"], "soc": state.get("electricitySurplus")})
```

固定路由：SDK会话 `/app-vehicle/v1/appKey/sdkAuth`，车辆列表 `/app-btkey/v1/btKey/queryBindList`，车况 `/app-vehicle/v2/appVehicle/queryVehStatusEV`，功能清单 `/app-vehicle/v1/appVehicle/getVehFuns`。

列表路径名称含 `btKey`，这里只读车辆记录，不签发、注册、领取、配对或使用蓝牙钥匙。本轮不新增短信、账号登录、远程控制或回执轮询；登录模块先取得 SDK token 后再传入。没有使用演示UUID或固定 `jetour-demo` 设备身份。

## 绑定与状态语义

- 车辆列表合并 `bindDtos`、`grantDtos`，结果附 `jetourListSources=["bound","granted"]` 等来源标记；来源不表示具体操作权限。
- 同一分组重复VIN报格式错误。跨分组重复VIN保留绑定整行，只加来源，不从分享记录补角色、昵称或权限。
- 每次车况/功能查询先读取当前账号原生列表，核对VIN后才请求。空列表或缺少该车时拒绝，不提供强制VIN回退。
- 返回数据有userId时核对当前SDK用户；车况必须同VIN。响应apiCode只允许精确路径或固定已知网关前缀加该路径。
- 锁态用严格布尔 `lockParameter`：true→标准 `doorLock="0"` 上锁，false→`"1"` 解锁，其它/缺失→`0xFFFF`。`unlockStatus`未核实，不覆盖锁态。
- 四门 `lfbfDoor/rhbfDoor/lrbfDoor/rrbfDoor` 映射前左/前右/后左/后右字段；已知0/1保留，陌生/缺失值未知，布尔不冒充整数。
- 尾门已知1开、2关，标准化1开、0关，保留存在的原始 `stspRawTrunkDoor`。
- SOC、电续航和坐标仅按明确字段加别名；null仍为null，不从电压推算百分比、不猜油耗单位。读取成功仍可能是历史上报快照。

## 验证与错误边界

保留严格RSA块、填充与大小校验，未照抄Java示例中较宽松的恢复逻辑。大写处理不受系统地区设置影响。业务成功要求 `status=SUCCEED` 且 `errorCode=200`；HTTP200不等于业务成功。错误保留服务器业务码和说明，不自动换品牌或重试。

六端离线测试覆盖签名、账号/设备切换、绑定+分享合并、跨VIN拒绝、错账号/路由、坏RSA填充及未知状态。Android AAR及鸿蒙HAR属于库构建结果，不等于真机端到端验收。用户报告原Java成功与本次SDK尚未联网验证应分别记录。
