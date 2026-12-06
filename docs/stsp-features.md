# STSP 高级功能（开发版，未实车验证）

六端增加同一套26个具名功能。协议范围来自原 Android STSP mapper `C1933stsp_d`，包括 `CmdTask` 及计划、场景数据类。只构造明确映射，额外参数、错误类型、缺失字段和未知功能在发送前拒绝。**这些是 STSP 专用接口，不能用于 NTSP、DTSP、智云或 QQ。** 不根据功能名自动切换车辆或改平台。

此接口与原 `controls.*` 的 NTSP 参数结构分开：调用者提供下表的 STSP 参数，不要把 `mainSwitch`、`planList`、`controlType` 等另一接口的字段直接传进来。所有参数名在六端完全一致；`enabled` 是整数0/1，不是布尔或字符串。下表的1/2等为实际报文值；不能跨功能套用。

## 入口

| 端 | 离线构造，无网络 | 显式提交（返回现有平台2票据） |
| --- | --- | --- |
| Python | `stsp_feature_command(feature, params)` | `client.submit_stsp_feature(vin, feature, params, model_code=..., pcode=...)` |
| Go | `STSPFeatureCommand(feature, params)` | `client.SubmitSTSPFeature(ctx, vin, feature, params, modelCode, pcode)` |
| PHP | `STSPFeatures::command($feature, $params)` | `$client->submitStspFeature($vin, $feature, $params, $modelCode, $pcode)` |
| Swift | `STSPFeatures.command(feature, parameters: params)` | `client.submitSTSPFeature(vin: vin, feature: feature, parameters: params, modelCode: ..., pcode: ...)` |
| Kotlin | `STSPFeatures.command(feature, params)` | `client.submitSTSPFeature(vin, feature, params, modelCode, pcode)` |
| Harmony | `STSPFeatures.command(feature, params)` | `client.stspFeature(vin, feature, params, modelCode, pcode)` |

Python从包导入 `stsp_feature_command`；鸿蒙从包导出 `STSPFeatures`。PHP使用项目 `autoload.php` 或 Composer 的 PSR-4 加载。Swift、Kotlin、PHP、Harmony 的 `STSPFeatures.catalog()`（Swift 为 `catalog` 属性）、Go `STSPFeatureCatalog()`、Python `stsp_feature_catalog()` 返回可独立读取的完整字段清单及未支持原因。

提交复用现有原始 STSP 入口，因此仍核对当前账号车辆、VIN、platform=2，固定 remoteControl 路径和外层身份，使用 SDKauth、加密签名及原有 beforeSubmit/不确定票据处理；不会绕过授权。modelCode 默认 KX65EV、pcode默认空；Go需要显式传这两个值。其他车型配置需按实际证据传入，不宣称一个默认型号兼容所有车辆。

成功提交只表示取得 sendId；仍调用原 `commandResult`/`waitForCommand` 等回执方法。网络异常不会自动重发，不提供自动回滚或自动停止。

## 功能与参数

| feature | 参数 | 实际指令与限制 |
| --- | --- | --- |
| `rapid_cool` / `rapid_heat` | enabled | quickCoolDown / quickWarmUp，0→2、1→1 |
| `air_clean` | enabled | airConditionerClean，0→2、1→1 |
| `high_temperature_sterilize` | enabled | highTempKillGerms，0→2、1→1 |
| `green_cabin` | enabled | GreenCabinAir 对应 GREENCABIN_AUTO，0→2、1→1 |
| `air_purifier` | enabled | AirPurifier，0→1、1→2；映射与上述功能不同 |
| `battery_preheat` | enabled | BATTERY_BAG_HEAT，0→preOutTime=1、1→preOutTime=0，不发送 value；preOutTime不是本接口的预约时间输入 |
| `charge_limit` | soc整数0–100 | CHARGE_TYPE=2，扩展CHARGETYPE_SOC；**可能启动即刻充电，不是纯查询或无副作用配置** |
| `charge_schedule` | 见下文 | 仅支持一条计划，不会接收多条后静默取第一条 |
| `travel_schedule` | 见下文 | RESERVATION_TRAVEL_CONTROL，包括TRAVEL_SWITCH和可选任务/时间/重复扩展 |
| `charging_flap` | enabled | ELECTRIC_OUTER_PORT，0→1、1→0，操作充电口盖，**不是对外放电** |
| `charging_port_lock` | enabled | ELE_LOCK_CHARGING_PORT_CONTROL，0→1、1→0 |
| `pet_mode` / `sentinel_mode` / `defense_mode` / `camping_mode` | enabled | REMOTE_DOG_MODE / REMOTE_SENTINE_MODE / REMOTE_DEFENSE_MODE / REMOTE_CAMPING_MODE，0→2、1→1；不附加未经映射的温度或时长 |
| `nap_mode` | enabled | 原包也使用REMOTE_CAMPING_MODE，但0→1、1→0；与camping_mode独立，不互设别名 |
| `vehicle_power` / `phev_power` | enabled | POWER_ON_OFF / POWER_PHEV，0→2、1→1；整车/PHEV电源，不等于发动机启停 |
| `remote_start` | 无参数 | REMOTE_START_UP=0，仅单向远程启动；没有虚构的关闭指令 |
| `welcome_light` | enabled=0；或enabled=1并传mode整数1/2/3 | LIGHT_SHOW_MODEL：关闭3，模式1/2/3→0/1/2；关闭时不接受会被丢弃的mode |
| `low_beam` | enabled | Light，无父value；DippedHlight扩展0→1、1→2 |
| `vehicle_inspection` | 无参数 | EXAM_CHECKUP，无value；这是提交自检任务，不是读取诊断结果 |
| `cab_overheat` | switch_state整数0/1，可选temperature数字字符串 | CAB_OVERHEAT_PROTECTION_MODE直接传switch_state，可选OVERHEAT_PROTECTION_TEMPERATURE；不推断车型温度范围 |
| `power_doors` | left_front/right_front/left_rear/right_rear，四项均为整数0/1 | REMOTE_CONTROL_DOOR及四门扩展；要求显式指定四门，不默认替调用者操作未指定车门。不是普通门锁 |
| `scene_control` | requests_json、changes_json | 两个参数均为JSON数组字符串，见下文 |

## 单计划预约充电

启用示例参数：`{"enabled":1,"repeat":0,"start_minute":1380,"duration_minutes":120}`。start_minute范围0–1439（当天分钟）；duration_minutes范围1–1440。repeat=0为原cycle首项0的映射（CHARGE_CYCLE=1）；repeat=1使用原非零重复映射（CHARGE_CYCLE=2）。不提供未经确认的任意星期组合。

上述示例生成CHARGE_TYPE=1，CHARGE_START=`000000230000`、CHARGE_END=`000000010000`、CHARGE_CYCLE=1，结束时间正确跨到次日。没有时区转换，使用操作者按车辆当地时间传入的分钟。

切回非预约分支必须明确传 `{"enabled":0,"repeat":1,"soc":80}`。原包此分支发送CHARGE_TYPE=2及SOC/重复扩展，**可能切到即刻充电，不是无副作用的删除计划**。当前没有经过证实的独立删除计划指令。缺失时长、传数组计划或不支持的重复模式都明确拒绝。

## 预约出行

启用要求enabled=1、start_minute（0–1439）、cycle。可选task_id为非负32位整数。cycle按原协议拼接后的字符串传入：`"0"`，或`"1-3-5"`等1–7不重复序列；不将0和其他值混用，不擅自转换星期起始日。报文拆分HOUR_TIME、MINUTE_TIME，REPEAT_TYPE保留字符串顺序。关闭enabled=0时，其余三项均可选，有传才发送，不静默选择或修改某个任务。

该接口对应原AppointmentTravel，不等同于NTSP独立预约空调接口。原包只取第一条计划，因此这里提供单任务结构，不接受多条列表。

## 场景组合

requests_json是`[{"type":1,"value":0}]`形式，每条必须恰有type/value两个有符号32位整数。changes_json是`[{"serialNo":"...","changeStatus":"1"}]`形式，每条必须恰有两个非空字符串（各UTF-8最多128字节）。单数组最多32条，至少一个数组非空。不要把展示名称或其他平台枚举当作type/value；本轮只确认字段结构，不声明所有场景类型的业务含义。

它们作为**字符串**写入SCENE_PARAM_LIST_V2与SCENE_CHANGE_LIST_V2扩展，父码SCENE_INSTRUCT_CONTROL_V2、父value为空字符串；不会将内层JSON展开成外层身份参数，也不会自动执行组合内未列出的功能。输入原字符串保留，避免双重编码或浮点转换。

## 能力与仍未支持的部分

`stspControls`能力视图增加上述26个功能。除已核实的charge_limit=00784、charge_schedule=00720、travel_schedule=00810、charging_port_lock=00764、remote_start=00779外，其余功能编号保持未知；不按中文名字猜权限号。sdk_supported仅说明本地能表达相应报文，不能证明本车硬件、账号权限或执行条件。

清单中的unsupported给出仍无法从当前证据实现的部分：独立预约空调、对外放电、天窗百分比/遮阳帘、后排通风/第三排座椅，以及运行时长。现有原始入口不能弥补未知指令语义，不用猜测的code/value冒充已支持。

## 验证与维护

本轮所有新增功能均未发送实车请求。六端共享49条正例、109条反例，覆盖26个feature、跨日时间、任务扩展顺序、内层场景结构、未知字段/类型拒绝；移动端同时构建验证。报文正确不代表实车执行成功。

`protocol/stsp_features.json`是字段及转换源，`tools/stsp_feature_templates/`是六端解释器模板。`python3 tools/generate_stsp_features.py --check`检查产物一致；改动需更新模板/清单后再生成，不只改某一端产物。生成检查需要Go的gofmt。

`protocol/stsp_feature_vectors.json`为独立审阅的预期报文，**不从构造器自动推算预期结果**。`python3 tools/sync_stsp_feature_vectors.py --check`检查六端测试副本一致。
