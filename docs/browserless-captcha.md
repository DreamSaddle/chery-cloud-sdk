# 无 WebView 的奇瑞短信验证（v0.14.0，实验功能）

这是显式选择的新路径：HTTP 获取挑战与两张图，定位单个水平拼图，在隔离 V8 中执行本次挑战的腾讯动态 TDC 脚本，提交验证，再由调用者发送短信。不启动浏览器，不加载 WebView，不伪造拖动轨迹。动态脚本仍来自服务方，因此不是完全脱离 JavaScript 的独立算法实现。

只适用于奇瑞汽车账号服务的腾讯位置挑战；NTSP、DTSP、STSP 共用这一账号验证层。QQ 的图形验证码、智云设备验证和捷途登录不走此接口。它们原有 SDK 接口不变。本版不会自动把现有滑块页面切换成求解服务。

## 两种运行方式

- Python 本机：安装 `pip install '.[protocol]'`（在 `python` 目录），macOS 另需 Node.js 22+ 和系统 `sandbox-exec`。网络、写文件、执行其他程序和无关文件读取被隔离策略禁止；策略不可用时直接失败。
- 六端共用服务：使用下述 Docker 部署，再通过自己的 HTTPS 反向代理访问。Python 服务负责 HTTP 与图像处理；独立 Node 容器执行脚本，禁用网络、只读根文件系统、非 root 用户、限制内存/进程。两个容器仅共享私有 Unix socket。`node:vm` 本身不是安全边界。

手机端和手表端没有内置 TDC 的原生运行器，必须显式配置私有 HTTPS 服务。服务并未默认部署到任何服务器；不能把本版理解为任意手机脱离服务即可本地求解。

```python
from chery_vehicle_sdk import LocalCaptchaSolver, CaptchaSolver
# client 是已构造的 CheryClient；phone 由宿主输入，不写在源码里。
client.send_sms_code_with_solver(phone, LocalCaptchaSolver())  # macOS 本地
# 或自己的 HTTPS 服务；token 与奇瑞账号 token 无关
solver = CaptchaSolver("https://captcha.example.com", helper_token)
client.send_sms_code_with_solver(phone, solver)
# 收到短信后仍调用原有 client.login_sms(phone, code)
```

## 服务部署

在仓库根目录：

```sh
# 自己生成并保存 token，勿提交到仓库。
export CAPTCHA_SERVICE_TOKEN="$(openssl rand -hex 32)"
docker compose -f services/captcha/compose.yml up -d --build
curl http://127.0.0.1:6580/health
```

默认仅监听宿主 `127.0.0.1:6580`，在现有 HTTPS 反向代理中转发 `/v1/captcha/solve`，保留 Authorization，关闭请求/响应正文日志，限制请求体 1 KiB、上游超时 35 秒。该服务用于个人/可信宿主，不要公开匿名访问；移动端使用个人实例凭证，不在分发给陌生用户的 App 中嵌入通用服务密钥。单实例全局每 30 秒最多开始一次，最多一个并发求解。

接口：`POST /v1/captcha/solve`，Bearer 为自建服务凭证，JSON 请求体必须为 `{}`，不接收手机号、密码、验证码、奇瑞 token 或 VIN。成功返回 `{"status":200,"data":{"platform":4,"ticket":"…","randstr":"…","appkey":"…","scene":"…"}}`；失败返回 HTTP 401/400/429/422 和无敏感细节的 code。服务本身不发送短信、不登录、不车控。

Linux 不使用 macOS 沙箱；必须使用隔离 worker，不要将不受信任的动态脚本直接放在宿主 Node 中执行。可用 `docker compose -f services/captcha/compose.yml down` 停止服务。

## 六端接入

| 端 | 构造私有服务客户端 | 单次发送短信 |
|---|---|---|
| Python | `CaptchaSolver(base_url, token)` | `client.send_sms_code_with_solver(phone, solver)` |
| Go | `NewCaptchaSolver(baseURL, token, nil)` | `client.SendSMSCodeWithSolver(ctx, phone, solver)` |
| PHP | `new CaptchaSolver($baseURL, $token)` | `$client->sendSmsCodeWithSolver($phone, $solver)` |
| Swift | `try CaptchaSolver(baseURL: url, token: token)` | `try await client.sendSMSCode(phone: phone, solver: solver)` |
| Kotlin | `CaptchaSolver(baseURL, token)` | `client.sendSmsCodeWithSolver(phone, solver)` |
| ArkTS | `new CaptchaSolver(baseURL, token)` | `await client.sendSmsCodeWithSolver(phone, solver)` |

均可先 `solve(phone)` 取得 `CaptchaTicket`，再 `consume(phone)` 将结果交给已有的 slideVerifyParam 短信参数。Swift 为 `solve(phone:)`、Go 为 `Solve(ctx, phone)` / `Consume(phone)`。票据只存内存，绑定手机号，有效期上限为发起求解后的 120 秒，发送前消费一次；即使短信请求超时或失败也不允许用同一票据重发。后端仍是有效性的最终判断方。不要打印、持久化或跨手机号复用票据。服务凭证、票据和报文需要由宿主控制日志脱敏。

内置 HTTP 实现禁止重定向和自动 POST 重试；注入自己的 Transport 时也必须满足这一约定。客户端只接受干净 HTTPS URL，服务请求超时 30 秒。求解器最多初始化两个挑战：只有未提交验证且图像候选不明确时才重新取图；验证 POST 最多一次，不明确的图不提交。服务拒绝或网络结果不确定后不自动重新验证、不自动回退 WebView、不重复发短信。界面可让用户主动选择原有人工滑块路径，需创建新会话。

## 验证范围

发布前的无浏览器原型已完成一次真实腾讯校验及一次短信发送，用户确认收件；样本总耗时约 1.44 秒，并不代表所有挑战、网络或设备的性能。首次图像不明确时已在提交前放弃。当前仅支持已识别的单个水平位置挑战，其他布局、强校验或脚本变化会显式失败，不能保证每次成功。

发布回归使用合成图、合成脚本和模拟 HTTP，不包含用户凭证、实时票据或下载的服务方脚本。Docker 烟测仅验证启动、鉴权、禁网配置和私有 socket 上的合成脚本，不触发真实验证码。跨平台 API 离线通过不等于每台手机的完整登录已实测。
