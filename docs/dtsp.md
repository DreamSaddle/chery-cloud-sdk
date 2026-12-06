# DTSP 车辆适配（platform=1）

从 0.6.0 起，Python、Go、PHP、Swift、Kotlin、ArkTS 按车辆列表的 `platform` 自动分流：`0` 走 NTSP，`1` 走 DTSP。0.10.0起另支持[平台2的STSP车况、权限及基础控制](stsp.md)，其他未知平台仍明确拒绝。不能根据登录态中 token 的前缀或是否存在多个 userId 判断车辆平台。

## 本次支持范围

现有登录与会话导入方式不变。`state`/`State` 获取 DTSP 车况，`permissions`/`Permissions` 获取权限。返回车况保留原始字段，VIN 必须与所选车辆一致。通用 `query_ntsp` / `QueryNTSP` / Apple `query` 仍仅接受 NTSP，不会把路径转发到 DTSP。

现有便捷控制方法和命名 `controls` 入口在 DTSP 上支持以下子集：

| 控制族 | DTSP 字段与限制 |
|---|---|
| 门锁 `lock` / `unlock` | `lockType` 转 `doorState` |
| 发动机 `engine` / start / stop | `controlType` 转 `engineState`，整数分钟 `times` 转 `engineTime` |
| 整车车窗 `window` | 原控制值 `0/1/2/3` 转为 DTSP `0/3/1/2`；单窗参数不支持 |
| 尾门 `tailgate` | `controlType` 转 `liftgateOperateState` |
| 寻车 `find_car` | 只接受 `controlType=3` 的组合模式；DTSP 无独立模式字段，其他模式拒绝 |
| 空调及座椅联动 `air` | 支持下表字段；其他字段拒绝，不会静默忽略 |

原有实验动作开关继续生效。其余 NTSP 目录动作在 DTSP 上会报不支持；目录中的 53 项不是 DTSP 车型能力清单。车端硬件、账号权限、停车状态、控制口令及其他服务端校验仍由车辆平台决定。

| SDK `air` 参数 | DTSP 字段 | 传输类型 |
|---|---|---|
| `airType` | `airType` | 整数 |
| `airControlType` | `airState` | 整数 |
| `temperature` | `airTemperature` | 字符串 |
| `times` | `airTime` | 整数值字符串，单位分钟 |
| `airPurControlType` | `airPurification` | 整数值字符串 |
| `frontDefrosting` / `backDefrosting` | `fWinHeatingState` / `rWinHeatingState` | 整数值字符串 |
| `mSeatHeating` / `pSeatHeating` | `dSeatHeatingState` / `pSeatHeatingState` | 整数值字符串 |
| `mSeatAiry` / `pSeatAiry` | `dSeatVentilateState` / `pSeatVentilateState` | 整数值字符串 |
| `blSeatHeating` / `bmSeatHeating` / `brSeatHeating` | `lSeatHeatingState2` / `mSeatHeatingState2` / `rSeatHeatingState2` | 整数值字符串 |
| `blSeatAiry` / `bmSeatAiry` / `brSeatAiry` | `lSeatVentilateState2` / `mSeatVentilateState2` / `rSeatVentilateState2` | 整数值字符串 |

## 鉴权与签名

生产主机为 `https://cloudrivechery.mychery.com:443`。DTSP 使用 SDK 登录态中的 `dtspUserId` 和 `sdk_token`，分别放在 `userId`、`access_token` 请求头，并附 `timestamp`、`nonce`。不会转发 NTSP 的 `Authorization` 或 `x-Rc-Pwd`。

请求 envelope 为 `appId`、`data`、`requestId`、`version="0100"`、`sign`。`data` 是紧凑 JSON 字符串；先对前四个 envelope 字段按名称排序，拼接 `key=value&`，末尾附加 `secretKey=<客户端固定参数>`，计算 SHA-256，再 Base64 并转大写。签名中的 `data` 与实际发送的字符串完全一致。

这里的固定参数来自原客户端的 DTSP 生产配置，不能用会话里的 `sdk.appSecret` 替换。构造 DTSP 请求、恢复会话或刷新 token 不会提交车控。

## 指令票据与回执

DTSP 提交体包含 `userId`、`vin` 和动作字段；没有 NTSP 的 `clientType`，也不生成客户端 `seq`。成功条件是外层 `resultCode="200"`，并返回非空 `data.seq`。该 seq 仅表示受理，随后使用 DTSP 回执接口查询。

票据新增 `platform`，旧票据默认 `0`。DTSP 票据为 `1`，回执查询按票据分流。仅 VIN 和 seq 都匹配的回执才可改变指令结果：`result=0` 且 `asyncLater=1` 或 `num=0` 表示仍在等待；其他正常的 `result=0` 表示成功，非零表示失败。外层 HTTP 成功或受理成功不表示车辆已经执行。

提交遇到传输错误或响应缺少服务端 seq 时，结果标为不确定，不自动重发。如果 seq 不可用，不能伪造编号轮询；应核实实际车况。即便请求超时，车辆也可能已经执行。

## 证据与验证边界

基线仍为 Android App 3.7.4。平台分发来自 `RealRemoteControlManager`；配置来自 `LionDigitalManager`、`DTSPModulesKt`；请求、动作、回执分别对照 `dtsp_e/dtsp_b`、`dtsp_f/dtsp_j`、`dtsp_h/dtsp_e`。JADX 缺失的提交公共字段与回执包装另用原 dex 字节码核验。

2026-11-28 经用户授权，用有效登录态实际验证：车辆列表返回 `platform=1`，DTSP 车况与权限接口均返回成功。车况具有上报时间，不能当成即时物理状态。本次没有发送锁车、发动机、车窗等实车控制指令；新增控制通过离线请求与回执测试，尚待各车型实车验证。STSP、蓝牙钥匙和 MQTT 未在此次适配中实现。

## iOS 本地集成修正（2026-11-29）

用户诊断日志中，空调接口 HTTP 200 / resultCode 401 对应 resultMessage“请求参数格式不正确”，不能按 HTTP 401 清理登录态。Apple 适配器用 DTSPParameterError 单独保留此错误说明；HTTP 401 仍为鉴权错误，不会自动重发控制。

空调请求缺少 airType 时，使用本次查询到的目标车辆 airType 字段，不猜测缺失值。此改动依据车辆列表字段及现有映射补齐请求，尚待实车验证能否解决该车型的参数拒绝。DTSP 提交单次超时提高为至少 60 秒，不增加重试；传输失败仍保留无 seq 的不确定票据。

## DTSP 616 唤醒失败（iOS 本地修正）

实际发动机启动日志返回 HTTP 200 / `resultCode="616"` / `resultMessage="车辆唤醒失败，请稍后重试"`，耗时约 25 秒，未返回服务端 seq。Apple SDK 以 `DTSPWakeupError` 保留明确错误含义；App 保留会话、清理提交前记录，不伪造回执或自动重发启动。

现有协议基线中，DTSP 发动机启动为 `engineState="1"`、`engineTime=15`，走 `vehicleCommand/engineState`；未确认 DTSP 的独立唤醒前置接口。目录 `vehicle_udp_awaken` 的 `/asc/v1/vc/wakeup` 属于 NTSP，不允许转发到 DTSP。此修改只改善错误处理，不代表已解决车端唤醒；需官方 App 同时段结果或官方 DTSP 请求证据进一步定位。
