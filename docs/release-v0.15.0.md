# v0.15.0 · 六端按车能力识别，分开远程与蓝牙权限

- 新增 `chery_features` / `CheryFeatures` / `VehicleCapabilities.cheryFeatures` 纯解析入口，六端使用同一份映射生成，并共用24组证据用例。
- 分别返回天窗、电动尾门、机械后备箱解锁的远程/蓝牙列出状态、子动作和 SDK 适配状态。BLE-only 不再混同于可云控；不同平台的编号表不混用，父级功能不会自动补出子动作授权。
- 补齐 STSP 天窗功能编号00714。有效非空清单中未列出返回 false；缺失、空、错误或重复清单保持 null。这是功能清单信息，不是“没有天窗”。
- 新视图另行提供，旧 profile 结构保留；既有 stspControls 的天窗列出状态按新核实编号修正。严格依赖该字段固定为 null 的调用方需更新判断。
- 增加 sunroofType、dkType、dkVersion 的配置解析；蓝牙地址及主机只输出存在性。硬件、当前执行条件、账号钥匙授权、设备注册和钥匙有效性不从菜单或配置擅自推断。
- 更新六端接入文档、生成一致性检查及回归用例。原车控提交逻辑不变，不自动执行控制、不自动探测车辆。

## 验证与边界

六端离线回归、Swift/iOS 编译、Android AAR 与 HarmonyOS HAR 构建通过。测试覆盖 BLE-only、子动作、平台编号混用、异常/重复清单、隐私字段不输出、输入不被修改及硬件未知。

静态依据为现有奇瑞 Android 3.7.4 样本，未对本版进行真实 VIN 联网验证，也未操作车辆。原厂入口可以因蓝牙权限而显示，不能当作云控授权或物理硬件证明。DTSP 天窗仍未提供控制适配；本版能力识别不等于补齐该控制。

蓝牙专用 `/dispatcher/app/key/biz/querySupportProto` 的业务体和响应模型已追到，但本版未接通在线鉴权，也未默认调用。`protocol_lookup_ready=false` 表示核心 SDK 未提供该在线查询，不能显示成车辆不支持蓝牙钥匙。高级 fetch 带本地数据库更新和回退，未将其用作只读能力检测。

[按车能力接入](chery-features.md) · [权限与车型能力](vehicle-capabilities.md)

仓库保持私有，以源码和 GitHub Release 附件分发；未发布到 PyPI、Maven Central、Packagist 或 OHPM。本版是 SDK 更新，不含手机 IPA 或生产部署。
