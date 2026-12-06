# 权限与车型能力（0.8.0）

开发分支新增 `trip_view_authorized`、`trip_management_authorized`、`trip_settings_authorized` 三态字段；对应奇瑞105/40301/40704。空列表保持null，智云尚未映射。详见 [行程角色权限](trip-records.md#行程角色权限)。这是返回对象的新增键，严格校验字段集合的调用方需允许这些键。

六端增加智云只读权限查询及两协议的车型/权限解析。必须区分车型动力类型、当前账号授权、车辆物理硬件，以及车辆此时是否满足执行条件。查询和解析不会开通权限或执行车控。

## 智云权限请求

`permissions(vin)`（Go为Permissions）先读取900车辆列表并确认唯一匹配，再请求**serviceType=972**。原App方法名虽然是net969，原始DEX中实际常量是972；不能按方法名发送969，也不自动回退到969。

请求data包含vin；isBluetoothAuth仅从匹配车辆元数据中明确的0/1取值，其他情况省略，不允许调用方任意覆盖。服务端成功后返回原始data对象，其中权限树字段保留原拼写`authoriy`。

三态权限函数沿指定路径逐层检查：

- `true`：路径上每一级均明确state=1。
- `false`：路径上存在明确state=0的父级或目标。
- `null` / nil / None：节点缺失、状态未知、重复ID、空树或格式不兼容。

权限树的外层wrapper id/state不作为授权条件，实际从children下的1/2/3等模块开始。数字ID限制到安全整数范围，数字字符串精确保留前导0。缺失权限不直接等于没有硬件，也不能把上次969的不同结构强行套进新树。

已确认云端路径：

| 功能 | 权限路径 | 控制指令 |
|---|---|---|
| 后备箱解锁 | 2/205/20502 | 1106，0002=1 |
| 电动尾门功能 | 2/207 | 只表示功能权限，不是硬件检测 |
| 电动尾门开启 | 2/207/20701 | 1108，3023=1 |
| 电动尾门关闭 | 2/207/20702 | 1108，3023=0 |

后备箱解锁不等于自动升起尾门；机械后备箱不能据此当作电动尾门。本次新增1106命令仅属于智云；奇瑞的权限识别不等于新增了一个同名机械解锁接口。新增动作名`trunk_unlock`（Swift `.trunkUnlock`）与原电动尾门动作分开，只有显式submit才会发送控制；本轮没有实车测试该新解锁命令。

## 奇瑞权限

原有`permissions(vin)`仍自动区分NTSP/DTSP。纯解析函数`cheryPermissionListed`按原SDK的id列表判断：有效非空列表中明确出现某ID为true，明确未出现为false；空列表、错误格式、重复目标ID保留unknown。

已从原Flutter枚举及映射核对：207/00717均为电动尾门功能，20502为后备箱解锁，20701/20702为电动尾门开/关。

其中另一套00717映射没有开/关子ID。因此profile只在明确出现叶ID时授权；未出现时，仅在车型platform=0或207家族已明确出现的legacy列表中报告false，其他结构保留unknown。不会因00717存在就补出开关授权。

## 动力类型

| 协议 | 主字段 | 解析范围 |
|---|---|---|
| 智云 | engineType | 1=electric纯电，2=hybrid混动，3=fuel燃油 |
| 奇瑞 | powerType | 本轮已验证2=hybrid、3=fuel；其他码含1暂为unknown，保留原始码 |

智云映射来自原App的EngineType枚举。奇瑞不能直接套用智云字段和枚举；当前未取得powerType=1的直接语义证据。unknown不默认燃油，不根据车名或有无电量猜动力类型。电量展示继续按是否上报有效电量判断，混动车也需要展示电量，不能只对electric显示。

## 统一profile

纯解析返回结构（合成示例）：

```json
{
  "schema_version":1,
  "protocol":"zhiyun0300",
  "powertrain":"fuel",
  "powertrain_field":"engineType",
  "powertrain_code":"3",
  "supports_remote_control":null,
  "trunk_unlock_authorized":true,
  "electric_tailgate_control_listed":false,
  "electric_tailgate_open_authorized":false,
  "electric_tailgate_close_authorized":false,
  "electric_tailgate_hardware":null
}
```

supports_remote_control仅透传车型元数据的布尔supportControl，不等于当前账号有权限，更不是尾门硬件字段。`electric_tailgate_hardware`本次始终未知：尚未发现足以可靠判定物理硬件的独立字段。其他授权布尔仅用于权限/界面判断，不保证指令能执行，也不自动改变已有submit逻辑；服务端权限和车辆状态仍然生效。

## 接入

选中的车辆对象应取自同一账号的vehicles列表，不默认选第一辆，权限需按同一VIN查询。切换账号或车辆后重新查询，不跨账号/VIN复用旧权限。

Python：

```python
from chery_vehicle_sdk import vehicle_profile, zhiyun_permission
permission = zhiyun_client.permissions(vin)
profile = vehicle_profile(selected_vehicle, 'zhiyun0300', permission)
can_open = zhiyun_permission(permission, ['2','207','20701'])
# 奇瑞：vehicle_profile(selected_vehicle, 'chery', chery_client.permissions(vin))
```

Swift：

```swift
let permission = try await zhiyun.permissions(vin: vin)
let profile = try VehicleCapabilities.profile(selectedVehicle,
    protocolName: "zhiyun0300", permissions: permission)
let canOpen = try VehicleCapabilities.zhiyunPermission(permission,
    path: ["2", "207", "20701"])
// 奇瑞传 protocolName: "chery"，permission来自CheryClient.permissions。
```

Go：`client.Permissions(ctx, vin)`、`VehicleProfile(vehicle, "zhiyun0300", permission)`、`ZhiyunPermission(body, []string{"2","207","20701"})`。未知授权为nil指针。

PHP：`$client->permissions($vin)`、`VehicleCapabilities::profile($vehicle, 'zhiyun0300', $permission)`、`VehicleCapabilities::zhiyunPermission($permission, ['2','207','20701'])`。

Kotlin：`client.permissions(vin)`、`VehicleCapabilities.profile(vehicle, "zhiyun0300", permission)`、`VehicleCapabilities.zhiyunPermission(permission, listOf("2","207","20701"))`。网络调用仍在后台线程执行。

ArkTS从包导入`VehicleCapabilities`，使用`await client.permissions(vin)`及相同静态方法。奇瑞permission为数组，智云为data对象，profile会按显式protocol分别解析。

## 证据与验证范围

智云Android2.0.017原DEX确认net969请求972，原Java权限解析逐层检查state1；尾门权限和指令分别追到按钮分支和mapper。奇瑞原Flutter权限枚举对象已核对family和叶节点映射。

本轮合法只读的奇瑞查询中，两个DTSP车型权限返回空列表，另一个NTSP车型返回查询/管理列表；这些情况都不能独立证明物理尾门类型。智云旧测试会话查询972返回0406（账号已在其他设备登录），未自动重新登录；本次972新API及新后备箱解锁命令为静态证据与离线请求测试，尚未取得本轮真实972成功响应或新1106执行回执。

测试不包含实际账号、VIN或钥匙材料。共同向量覆盖缺失、父级拒绝、重复ID、未知状态、两套权限结构、动力字段分离，以及授权不能证明硬件。CI校验`python tools/generate_capability_vectors.py --check`。

## STSP 功能清单与能力视图

开发版六端增加纯解析函数，输入必须是同一账号、同一 VIN 的 `permissions(vin)` 返回值：Python `stsp_controls(permission)`；Swift/Kotlin/ArkTS `VehicleCapabilities.stspControls(permission)`；PHP `VehicleCapabilities::stspControls($permission)`；Go `STSPControls(permission)`。

STSP 返回 `{"funs":[{"cmdId":1,"cmdCode":"00623","cmdName":"..."}],...}`，不沿用 NTSP 的 `id` 列表或智云 `authoriy` 树。解析使用 cmdCode 的原字符串，保留前导零，不按中文名称猜测，不将 cmdId 当权限号。

返回 `{"schema_version":1,"platform":"2","controls":{...}}`，每个常用动作包含：

| 字段 | 含义 |
| --- | --- |
| `sdk_supported` | 本地已实现该动作的有限参数映射，原十一类与高级功能26类的有限参数映射均为 true |
| `permission_code` | 已核实的功能清单编号；天窗已核实为00714 |
| `service_listed` | 有效非空 funs 中出现编号为 true，未出现为 false；缺失、空、错误格式或重复编号为 null |
| `account_authorized` | 当前保持 null，功能清单不足以证明账号执行权限 |
| `hardware` | 当前保持 null，不从功能菜单推断实车硬件 |
| `executable` | 当前保持 null，停车、在线、充电枪等执行条件没有从清单中确认 |

`front_defrosting` 是能力视图的子功能键，实际通过 `air({"frontDefrosting":"0"/"1"})` 调用，不是独立的命名控制动作。

已核实编号：前挡除霜00657、门锁00623、寻车00625、尾门00717、方向盘加热00718、座椅00719、即刻充电00749、远程启动00779、空调1010、车窗00715。它们是功能族而非每个开/关动作的授权叶节点；座椅族存在也不意味着每排座椅均支持加热或通风。

原有 `profile(vehicle,"chery",permission)` 在 platform=2 时也解析 funs 的尾门功能列出状态；尾门开/关授权、机械解锁、行程权限和物理硬件继续保持 unknown，不将旧平台的 id 或父级功能当作授权。旧 profile 返回字段集合保持不变，新完整控制能力使用独立 stspControls 视图。

界面可据 SDK 支持范围提供配置；服务端明确未列出的功能可以标注“未列出”。unknown 应显示“待确认”，不要显示“无此硬件”或自动发控制探测。此功能不会更改既有 submit 的授权策略，不会注册设备或领取钥匙。

STSP高级能力增加26个具名feature，入口及明确未支持原因见[高级功能](stsp-features.md)。功能清单编号未核实的条目，service_listed仍为null；不能因为sdk_supported为true就自动执行。


v0.15.0 新增[按车功能与远程/蓝牙分离视图](chery-features.md)。旧profile结构保持不变，新入口保留硬件和执行条件的未知状态。
