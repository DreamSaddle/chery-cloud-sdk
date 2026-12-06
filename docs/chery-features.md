# 按车识别功能：远程、蓝牙与配置分离（v0.15.0）

新增纯离线解析入口，输入同一账号、同一 VIN 对应的车辆列表记录和 `permissions(vin)` 成功结果。它不查询网络、不缓存、不注册设备、不领钥匙，也不控制车辆。不要把请求异常包装成空权限再判断为“不支持”，切换账号或 VIN 后必须重新取权限。

旧 `vehicle_profile` / `VehicleCapabilities.profile` 保留现有结构；新视图另行提供，避免让原有严格字段解析器失效。现有 `stspControls` 另补已核实的天窗编号 `00714`：有效非空清单中缺少该编号返回 false，空/错误清单仍为 null。这个 false 表示“本清单未列出”，不是“没装天窗”。

## 六端入口

| SDK | 纯解析调用 |
|---|---|
| Python | `chery_features(vehicle, permissions)`，从包根导入 |
| Go | `cherysdk.CheryFeatures(vehicle, permissions)` |
| PHP | `VehicleCapabilities::cheryFeatures($vehicle, $permissions)` |
| Swift | `try VehicleCapabilities.cheryFeatures(vehicle, permissions: permissions)` |
| Kotlin | `VehicleCapabilities.cheryFeatures(vehicle, permissions)` |
| ArkTS | `VehicleCapabilities.cheryFeatures(vehicle, permissions)` |

PHP 也可调用 `CheryFeatures::profile`，Kotlin、ArkTS 可调用 `CheryFeatures.profile`。这里不混入智云权限树；智云继续走自身的 `profile` / `zhiyunPermission`。

```python
from chery_vehicle_sdk import chery_features
# selected_vehicle 来自本次所选车辆，不默认选多车列表中的第一辆。
permission = client.permissions(selected_vehicle['vin'])
view = chery_features(selected_vehicle, permission)
sunroof = view['features']['sunroof']
# 可以是 remote_listed=False、ble_listed=True：原厂显示按钮，但只在蓝牙通道列出。
```

## 输出含义

`schema_version=1`；`platform` 是规范化的 0/1/2 字符串或 null。
`permission_source` 为 `id_list`、`stsp_funs` 或 `unknown`。`permissions_valid` 只表示本函数能严格解析格式，不表示已验证服务端签名、账号权限或硬件。当前兼容 NTSP/DTSP 的平面 id 列表，以及 STSP 的 `funs[].cmdCode`。新视图按所选平台使用对应编号表，不把 STSP 的00714/00717用于NTSP/DTSP云端判断；不沿用旧profile的跨编号表兼容推断。编号字符串必须精确匹配数字（STSP cmdCode允许字母数字），不修剪空白或控制字符。空列表、字段错误、重复编号或超过4096行时保留未知；不递归猜测陌生权限树。

`features` 包含 `sunroof`、`electric_tailgate`、`trunk_unlock`。每项分别返回：

- `remote_listed`、`ble_listed`：该通道的功能族是否明确列出；未核实的映射保持 null。
- `any_channel_listed`：三态 OR，true 只表示至少一个通道列出；false 只在两通道均明确未列出时出现。不得据此开启云端调用。
- `remote_actions`、`ble_actions`：已核实的子动作编号是否列出。功能族不会自动补出子动作；STSP 功能清单不能证明叶节点授权，子动作保持 null。
- `remote_permission_codes`、`ble_permission_codes`：本适配器使用的编号来源，属于解析规则，不是车辆返回的支持清单。
- `remote_sdk_supported`：核心云端 SDK 是否提供该平台动作适配入口。NTSP/STSP 天窗为 true，DTSP 天窗为 false；三平台电动尾门有入口，奇瑞机械解锁尚无已核实命令，返回 false。true 不保证覆盖这辆车的每种天窗型号和操作方式。
- `ble_sdk_supported=false`：此云端能力适配器不提供蓝牙控制；不会因为 BLE 权限存在就调用 BLE 实验模块。
- `hardware`、`executable`：保持 null。没有从本轮证据证明物理硬件和当前执行条件。

例如平台0返回 `[{'id':'1130'}, {'id':'113001'}]` 时，天窗 `remote_listed=false`、`ble_listed=true`、`remote_actions.open=false`、`ble_actions.open=true`。这不是云端开天窗授权，也不是 SDK 已实现蓝牙开天窗。

## 已核实编号

| 功能 | 远程编号 | 蓝牙编号 |
|---|---|---|
| 天窗功能族 | NTSP/DTSP：209；STSP：00714 | 1130 |
| 天窗开 / 翘起 / 关 | 20901 / 20902 / 20903（仅适用已识别 id 结构） | 113001 / 113002 / 113003 |
| 电动尾门功能族 | NTSP/DTSP：207；STSP：00717 | 1127 |
| 电动尾门开 / 关 | 20701 / 20702（仅适用已识别 id 结构） | 未核实，不猜测 |
| 机械后备箱解锁 | 20502 | 100902 |

STSP 只把已核实的 00714/00717 功能族用于 funs，不能将 1130/1127 等 BLE 编号当成另一套云平台编号。

## 车辆配置与蓝牙钥匙

`vehicle_configuration.sunroof_type` 保留规范化原码，0 显示 `electric`，1 显示 `panoramic`，其他值为 `unknown`。原 App 用 `sunroofType` 选择天窗命令种类，不能根据缺失、0 或 1 直接确认硬件是否存在，也不把这个字段自动转换成云控 `skylightType`。

`vehicle_configuration.bluetooth_key` 返回 `dk_type`、`dk_version`（规范化为数字字符串），以及 `address_present`、`host_present`。不输出蓝牙地址和主机值。`configuration_present` 仅表示 dkType 非零或蓝牙地址信息存在；不是支持、授权、开通或钥匙有效的证明。存在性检查只检查非空、非0及基本输入边界，不验证 MAC 或主机格式。未知 dkType/dkVersion 不映射成臆测的厂商/协议名称。

`hardware`、`account_authorized`、`device_registered`、`key_active` 仍各自为 null。`protocol_lookup_ready=false` 表示核心 SDK 本次尚未提供默认在线协议查询，不能显示为“该车不支持蓝牙钥匙”。

## 专用协议查询的新证据与未接通边界

已从原生 DEX 恢复 `/dispatcher/app/key/biz/querySupportProto` 的业务体构造：先放当前 VIN，再合并真实设备钱包 `walletFrameworkInfo` 的键值。默认钱包实现可返回空对象；部分 Android 厂商加入钱包/钥匙框架版本，华为则还有嵌套设备能力。不能伪造其他设备的钱包信息，也不能把账户 token 或 deviceId 随意补到业务体；认证与签名由独立 headers 构造。

响应外层 `code/msg/body`；现有代码接受 `200` 或 `000000`，body 为 `IssueResult(issueToken,targetList)`。targetList 的 DkChannel 带整数 bleFlag/nfcFlag/uwbFlag/protocolFlag 等。protocolFlag 可为1、6、7、11、12、13，绝不能转成 bool；必填字段缺失不能补0。只看 bleFlag 不足以证明车辆物理硬件，空 targetList 也尚未证实可当权威否定。issueToken 不应展示或记录到普通日志。

高级 `FetchNewSupportedProtocol` 会读取和删除/更新本地数据库，还带兼容默认记录分支。不能直接调用它并把缓存出现的协议当作远程服务确认。本版没有调用该流程，没有默认查询服务器、注册设备或领取钥匙。后续在线适配还需核对授权 transport、实时响应和完整标志枚举。

## 界面建议和验证

远程未列出但蓝牙已列出时，可显示“仅蓝牙通道列出”；云端 SDK 未适配时显示“暂未适配”，不要误写“车辆不支持”。没有证据的硬件显示“待确认”。所有控制仍须用户主动操作，由服务端授权和最终回执判断执行，不由本解析器触发。

依据是已有奇瑞 Android 3.7.4 样本，包 SHA256 为 `740b8ae5cdc32a9f5d0e36c270dd8a772e803460385bbaca3ab71644a306379a`，包内 libapp.so 与已保存 Blutter 原始身份核对一致。权限映射的远程/BLE 分层和 `sunroofType` 命令种类来自具体调用分支，不是仅从字符串猜测。不会宣称所有最新 iOS/车型已验证。

六端共用 `protocol/chery_feature_profile.json` 生成适配器；`vehicle_capability_vectors.json` 的独立断言覆盖 BLE-only、不补子权限、未知/错误/重复清单、STSP、DTSP未适配、配置与硬件分离、字符串边界及输入不被修改。`python tools/generate_chery_features.py --check` 检查六端生成一致性。
