# STSP 平台 2：车况、权限与实验控制

车辆列表中的 `platform=2` 对应 STSP。它使用独立的 RSA SDK 鉴权、AES 业务请求和签名。本版接入车况、功能清单、常用控制及执行回执，并开放原始指令入口供其余控制实验使用。


## 开发版高级功能

六端另提供26项STSP专用具名功能，覆盖充电单计划、电池预热、座舱、场景、灯光、整车电源、自检等。完整参数、调用入口、副作用和明确未支持原因见[高级功能文档](stsp-features.md)。这些功能不沿用NTSP的同名参数，也没有进行本轮实车控制。

## 开发版常用控制

六端使用现有 `controls` / 通用命名控制入口，车辆列表 `platform=2` 自动路由到 STSP；沿用显式实验开关，不回退到 NTSP。iOS 配置界面同步开放下表动作。以下是**统一接口参数**，不是原生 CmdTask 的状态编号：

| 动作 | 参数 | STSP 报文 |
| --- | --- | --- |
| `find_car` | 整数 `controlType=1/2/3` | `FindCar`，值分别 `0/1/2` |
| `sunroof` | 字符串 `skylightType="0"`、`controlType="0"/"1"/"2"` | `SkyWindow`，值分别 `1/0/3` |
| `charge_start_stop_control` | 字符串 `controlType="0"/"1"` | `CHARGE_TYPE`，值分别 `0/2` |
| `steering_wheel_control` | 字符串 `controlType="0"/"1"`，可选整数 `level` | `STEERING_WHEEL_HEATING`，值分别 `2/1`；扩展见下文 |
| `air`（独立前挡除霜） | 仅字符串 `frontDefrosting="0"/"1"` | `DEFROSTING`，值分别 `2/1`；不得混入空调开关、温度、时长 |
| `seat` | 座位参数与档位 | [座椅加热与通风范围](../SEAT_CONTROL.md) |

寻车统一接口的 `3` 是原 NTSP 的鸣笛闪灯组合值，它先对应原生 FindCar state=1，再转成 STSP 值2；不能直接拿统一编号套用原生任务映射。

天窗只支持整窗关闭/打开/通风；`skylightType="1"`、百分比 `skylightPosition` 均明确拒绝。方向盘指令固定发送 `STEERING_WHEEL_HEATING_TEMPT=0`，并发送 `HEATING_GEAR_TEMPT=level`；省略 level 时为原实现的默认0。level 校验为非负32位整数，具体车型可用档位仍以服务端为准，不声明0–3等未经证实的档位范围。新动作不映射 `times`，传入时明确拒绝。充电启停不会删除或修改预约充电计划，也不自动插枪或保证充电条件满足。

Python 示例（其余语言沿用现有命名控制方法）：

```python
# 仅在操作者明确选择动作后调用，示例不会自动执行。
ticket = client.controls.sunroof(
    {"skylightType":"0", "controlType":"0"}, vin=vin, allow_unverified=True)
result = client.wait_for_command(ticket)

permission = client.permissions(vin)
from chery_vehicle_sdk import stsp_controls
view = stsp_controls(permission)
# view["controls"]["sunroof"]["sdk_supported"] 为 True；
# 天窗功能编号00714已核实；仅代表清单列出状态，不证明硬件或账号授权。
```

能力 API 不发请求、不自动提交控制、不替代服务端授权；详见[三态能力视图](vehicle-capabilities.md#stsp-功能清单与能力视图)。

本轮依据原 Android `C1933stsp_d` 指令转换、`C0185bfg_n` 统一参数转换及历史 `getVehFuns` 的 `funs[].cmdCode` 响应。六端共享合成向量覆盖枚举转换、扩展结构、未知参数拒绝、空清单、格式错误和重复编号。新增控制未发送实车请求，离线通过不代表车辆已执行；继续查询原 sendId 回执，不自动重发。

## 0.10.1 实验功能

普通接口新增解锁、发动机启停、车窗开/关/通风、尾门开/关。Python原有 `unlock`、`stop_engine`、`control_tailgate` 等入口仍沿用其 `allow_unverified` 参数；通用控制沿用各端已有显式实验参数。原App映射和字段依据如下，除锁车、24℃空调开关取得过回执外，均未实车验证。

| 功能 | STSP指令 | 值 |
|---|---|---|
| 锁车/解锁 | `Fortification` | 字符串 `"0"` / `"1"` |
| 发动机启动/熄火 | `StartVehicle` | 整数 `1` / `2` |
| 尾门开/关 | `TRUNK_DOOR` | `1` / `2` |
| 车窗关闭/通风 | `WINDOW_ALL` | `2` / `1` |
| 四窗打开 | `WinSkylight` | `extCmd`中四窗均为`2` |
| 整车单向远程启动 | `REMOTE_START_UP` | `0`；没有已确认的配套关闭指令 |
| 整车上下电 | `POWER_ON_OFF` | 原状态1→`1`，原状态0→`2`，与远程启动独立 |
| PHEV电源 | `POWER_PHEV` | 原状态1→`1`，原状态0→`2` |
| 寻车 | `FindCar` | 原CmdTask状态1→`2`、2→`1`、其他→`0`；未证明与NTSP模式编号相同 |
| 天窗 | `SkyWindow` | 原状态0→`1`、1→`0`、2→`3` |
| 快速降温/升温 | `quickCoolDown` / `quickWarmUp` | 原状态0→`2`，其他保持 |
| 充电启停 | `CHARGE_TYPE` | 原状态0→`0`、1→`2`、其他→`1`；不能沿用NTSP0/1 |

四窗子码为 `leftBackWindow/rightBackWindow/leftFrontWindow/rightFrontWindow`。通用接口只自动转换已明确映射的子集；其余功能通过下述原始入口提供，不宣称原NTSP门面已逐项兼容。

## 原始指令入口

| 端 | 方法 |
|---|---|
| Python | `submit_stsp_experimental(vin, command, model_code='KX65EV', pcode='')` |
| Go | `SubmitSTSPExperimental(ctx, vin, command, modelCode, pcode)` |
| PHP | `submitStspExperimental(vin, command, modelCode='KX65EV', pcode='')` |
| Swift/Kotlin | `submitSTSPCommand(vin, command, modelCode, pcode)`（后两项有默认值） |
| Harmony | `stspCommand(vin, command, modelCode='KX65EV', pcode='')` |

```python
# 发动机启动/熄火，与整车单向远程启动区分。
ticket = client.submit_stsp_experimental(vin, {"code": "StartVehicle", "value": 1})
result = client.wait_for_command(ticket)
ticket = client.submit_stsp_experimental(vin, {"code": "StartVehicle", "value": 2})
result = client.wait_for_command(ticket)

# 整车单向远程启动：不虚构相反值作为关闭。
ticket = client.submit_stsp_experimental(vin, {"code": "REMOTE_START_UP", "value": 0})
```

仅对车辆列表中选定的platform2发送。传入的是 `command` 对象，不是整个请求体：SDK固定外层身份、VIN、目标接口；允许配置modelCode/pcode，不能据此绕过服务端授权。递归校验code非空、value等字段为JSON标量、extCmd为对象数组，并限制深度、节点和大小。不自动生成反向指令，不自动重试；继续使用平台2票据及匹配sendId的回执。

原包中同一路径还出现下列主码及扩展字段，均可通过原始入口表达：`AirPurifier`、`highTempKillGerms`、`airConditionerClean`、`GREENCABIN_AUTO`、`DEFROSTING`、`SEAT_VEN`、`SEAT_HEATING`、`BATTERY_BAG_HEAT`（使用`preOutTime`）、`ELECTRIC_OUTER_PORT`、`REMOTE_CONTROL_DOOR`、`STEERING_WHEEL_HEATING`、`RESERVATION_TRAVEL_CONTROL`、`ELE_LOCK_CHARGING_PORT_CONTROL`、`LIGHT_SHOW_MODEL`、`REMOTE_DOG_MODE`、`REMOTE_SENTINE_MODE`、`REMOTE_DEFENSE_MODE`、`REMOTE_CAMPING_MODE`、`Light`、`EXAM_CHECKUP`、`CAB_OVERHEAT_PROTECTION_MODE`、`SCENE_INSTRUCT_CONTROL_V2`。代码出现不代表本车具备硬件或账号有权限；各功能需要使用对应原协议值及扩展字段，不能统一套开1关0。

地理围栏 `addFenceInfo` 等非remoteControl管理接口不属于原始车控入口。原包的NapMode与CampingMode共用代码但枚举不同，未创建易混淆的自动别名。

### v0.10.0 请求结构修复

v0.10.0 Swift/Kotlin曾把command和扩展字段扁平化。0.10.1统一为 `body.command={code,value,extCmd:[{code,value}]}`，新增与协议样例独立对照的测试。此前联网成功来自独立探针，不是这两个公共客户端；请升级后再测试。

## 基础控制

六端沿用原有锁车、通用空调控制及票据查询入口，根据车辆平台自动分流。空调参数使用 `airType="0"`、`airControlType="1"/"0"`，开启时传 `temperature`，同时下发主副驾温度；不要使用显式QQ/NTSP控制入口操作STSP车辆。

```python
ticket = client.lock(selected_vin)
result = client.wait_for_command(ticket)

ticket = client.controls.air(
    {"airType": "0", "airControlType": "1", "temperature": "24", "times": "5"},
    vin=selected_vin, allow_unverified=True)
result = client.wait_for_command(ticket)
# 完成测试后关闭空调。
ticket = client.controls.air({"airType": "0", "airControlType": "0"},
    vin=selected_vin, allow_unverified=True)
```

STSP未映射运行时长，现有通用入口的 `times` 参数不构成自动关闭承诺。开关以明确指令控制。通用空调入口拒绝座椅、净化等其他座舱参数，座椅改用独立 `seat`；其余未映射的功能仍使用原始指令入口，不能静默当作普通空调开关。

提交只发送一次，使用服务器返回的 `sendId` 建立平台2票据。查询回执必须匹配同一 `sendId`，`CMD_PROCESSING` 为等待，`CMD_SUCCEED`/`CMD_START_SUCCEED` 为成功，其他状态为失败，保留 `failedReason`。受理不等于执行成功。网络异常导致受理不明确时不自动重发；没有服务器票据时也不伪造票据查询。

本版沿用原客户端控制外层 `modelCode=KX65EV` 与空 `pcode`；仅当前测试车辆的成功回执提供了兼容证据，其他车型和账号可能拒绝。

## 使用

沿用当前奇瑞账号登录和车辆列表。六端原有 `state`、`permissions` 接口根据选中车辆的平台自动分流，不需要调用方修改平台值，也不需要额外输入另一套账号密码。

```python
with CheryClient(store=store) as client:
    client.restore()
    cars = client.vehicles()
    # 由用户从返回列表中选择车辆；多车时不自动取第一辆。
    state = client.state(selected_vin)
    energy = state.energy
    permissions = client.permissions(selected_vin)
```

Python、Go、PHP、Swift 使用包内独立 `stsp_defaults.json`。Android 使用 `Config.bundled(context)` 会加载STSP配置；若调用 `Config.fromJson()` 自定义配置，需把STSP配置对象放入 `stsp` 键。鸿蒙使用 `StspConfig.fromJson()` 加载 `chery_stsp_defaults.json` 并传给客户端的第四个构造参数，详见 [鸿蒙接入](../harmony/README.md#stsp-平台-2)。普通旧配置与其他平台行为不变。

## 返回与边界

- 车况来自 `queryVehStatusEV`，返回VIN必须与所选车辆一致；原始STSP字段保留。
- `soc` 增加公共电量别名 `electricitySurplus`，`electricEnduranceMileage` 增加 `electricitymileage`，供现有能量解析器读取；0%有效，无效哨兵值不会当作电量。
- STSP门锁1/2转换为公共门锁0/1，尾门2/1转换为公共关闭0/打开1，未知值为 `0xFFFF`。转换前的值保留在 `stspRawDoorLock` / `stspRawTrunkDoor`。
- 经纬度统一为 `lat/lon`。Python、Go、PHP 的默认安全车况导出隐藏位置；Swift/Kotlin/ArkTS 的原始JSON仍属于含位置的敏感车况，调用方自行选择展示与持久化字段。
- `acquisitionTime` / `uploadTime` 为原始时间戳；数据可能是旧快照，接口成功不代表车辆此刻在线，也不会为刷新车况自动唤醒车辆。
- 权限返回原始STSP对象，包含 `funs`，每条有 `cmdId/cmdName/cmdCode`。它与NTSP权限树不是相同结构，不能把条目数量当作硬件支持或操作授权证明。
- 第三平台（HTSP=3）、第四平台（RTSP=4）不在本次适配范围。

## 会话与错误

复用正常换票所得SDK token及 `stspUserId` 完成 STSP SDKauth。认证返回的会话密钥只保留在当前客户端内存，按SDK token、STSP用户及设备身份绑定；不加入Session导出，不写入现有登录态缓存。token或身份变更后重新鉴权。

请求不会自动重试或切换至其他平台；业务错误保留服务端错误码及可用说明。响应Base64允许服务端ASCII换行和空白，其余字符仍校验。公钥恢复服务端RSA编码并检查PKCS1填充，不将它描述为独立响应签名验证。

## 实测范围

在用户授权下，对尾号9600的 X3L REEV 完成SDKauth、车辆资料、车况及功能清单读取，使用现有账号登录态，无需重新登录。服务端返回53项功能条目；快照示例为电量70.4%、纯电续航135 km、燃油续航397 km。这些是采集时的样本，不能当作持续实时状态。

Python公共 `state()`、`permissions()` 已联网验证；Swift公共接口也已在macOS上完成同一车辆的鉴权、车况及53项功能清单读取。2026-12-01经用户授权，独立协议探针完成锁车、指定24℃开启空调、关闭空调，均取得匹配票据的 `CMD_SUCCEED` 执行回执。不带温度的一次开启返回执行超时，不能仅凭这两次结果断言原因。本轮结束时关闭空调也收到成功回执。

用户未观察实车动作，上述成功限于车辆执行回执。六端公共控制接口有离线契约测试，各移动端真机请求与现场行为仍待用户验证；整车远程启停未发送，不属于已验证功能。
