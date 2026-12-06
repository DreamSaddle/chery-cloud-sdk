package cherysdk

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const SliderPageURL = "https://hybrid-sapp.chery.cn/pages/switch/indexTX"
const SliderAppkey = "FFFF0000000001824788"
const lightweightSliderHTML = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<meta name="color-scheme" content="light dark">
<title>安全验证</title>
<style>
:root{color-scheme:light dark;--bg:#f5f7fb;--card:#fff;--ink:#182337;--muted:#738097;--line:#e8edf5;--accent:#3977f6;--soft:#edf3ff;--danger:#c55a32}
*{box-sizing:border-box}html,body{margin:0;min-height:100%;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif}body{background:var(--bg);color:var(--ink);font-size:15px;-webkit-text-size-adjust:100%}
main{min-height:100vh;min-height:100svh;display:flex;flex-direction:column;justify-content:center;align-items:center;padding:28px 24px max(28px,env(safe-area-inset-bottom));gap:22px}
.card{width:100%;max-width:380px;text-align:center;background:var(--card);border:1px solid var(--line);border-radius:26px;padding:32px 24px 24px;box-shadow:0 12px 40px rgba(28,53,96,.04)}
.emblem{margin:0 auto 22px;display:grid;place-items:center;width:72px;height:72px;border-radius:24px;background:var(--soft);color:var(--accent)}svg{width:36px;height:36px;display:block}
h1{margin:0 0 10px;font-size:23px;line-height:1.4;font-weight:650;letter-spacing:.3px}.intro{margin:0 auto;color:var(--muted);font-size:14px;line-height:1.8;max-width:270px}
.state{margin-top:26px;display:flex;align-items:center;justify-content:center;gap:9px;min-height:48px;padding:12px 10px;border-radius:14px;background:var(--bg);font-size:13px;line-height:1.6}
.spinner{flex:none;width:16px;height:16px;border:2px solid var(--line);border-top-color:var(--accent);border-radius:50%;animation:spin .9s linear infinite}body[data-state="ready"] .spinner,body[data-state="success"] .spinner,body[data-state="error"] .spinner{display:none}body[data-state="error"] .state{color:var(--danger)}body[data-state="success"] .state{color:var(--accent)}
#cancel{width:100%;min-height:44px;margin-top:12px;padding:10px 16px;border:0;border-radius:12px;background:transparent;color:var(--muted);font:inherit;font-size:14px;cursor:pointer;-webkit-tap-highlight-color:transparent}#cancel:active{background:var(--soft)}#cancel:focus-visible{outline:3px solid var(--accent);outline-offset:2px}
.foot{margin:0;text-align:center;color:var(--muted);font-size:12px;line-height:1.8}.foot span{display:block}
@keyframes spin{to{transform:rotate(360deg)}}@media(prefers-reduced-motion:reduce){.spinner{animation:none}}
@media(prefers-color-scheme:dark){:root{--bg:#0d1420;--card:#172130;--ink:#edf3fe;--muted:#9aaac0;--line:#27364a;--accent:#85adff;--soft:#23344f;--danger:#ffb18d}.card{box-shadow:none}}
@media(max-height:480px){main{padding:16px;gap:12px}.card{padding:20px}.emblem{width:52px;height:52px;border-radius:18px;margin-bottom:14px}.emblem svg{width:28px;height:28px}.state{margin-top:16px}h1{font-size:20px}}
</style>
</head>
<body data-state="loading">
<main>
<section class="card" aria-labelledby="title">
<div class="emblem" aria-hidden="true"><svg viewBox="0 0 40 40" fill="none"><path d="M20 4.5 32 9v10.5c0 7.1-5.2 12.2-12 16-6.8-3.8-12-8.9-12-16V9L20 4.5Z" stroke="currentColor" stroke-width="2.1" stroke-linejoin="round"/><path d="m14.2 19.6 4.1 4.1 7.6-8" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/></svg></div>
<h1 id="title">完成安全验证</h1>
<p class="intro">请按提示拖动滑块<br>验证完成后即可继续获取短信验证码</p>
<div class="state"><span class="spinner" aria-hidden="true"></span><span id="status" role="status" aria-live="polite" aria-atomic="true">正在准备验证，请稍候…</span></div>
<button id="cancel" type="button">取消并返回</button>
</section>
<p class="foot">验证过程需要网络连接</p>
</main>
<script>
(function(){'use strict';
var nonce=window.__CHERY_SLIDER_NONCE__||'__SDK_SLIDER_NONCE__';
var status=document.getElementById('status'),captcha=null,done=false;
function state(mode,text){document.body.setAttribute('data-state',mode);status.textContent=text;}
function emit(method,data){if(done)return;done=true;clearTimeout(timer);var bridge=window.spBridge;if(!bridge||typeof bridge.postMessage!=='function'){state('error','验证连接中断，请关闭后重试');return;}bridge.postMessage(JSON.stringify({method:method,data:data||{},bridge_nonce:nonce}));}
function fail(reason){state('error','暂时无法完成验证，请返回后重试');emit('sliderError',{reason:reason});}
var timer=setTimeout(function(){fail('load_timeout');},20000);
if(!nonce||nonce==='__SDK_SLIDER_NONCE__'){clearTimeout(timer);state('error','验证未能准备好，请返回后重试');return;}
function callback(res){if(done)return;if(res.ret===2){emit('dismiss');return;}if(res.ret===0&&(res.errorCode===undefined||res.errorCode===0)&&typeof res.ticket==='string'&&res.ticket.length>0&&!/^(?:t|tr)error_/.test(res.ticket)&&typeof res.randstr==='string'&&res.randstr.length>0){state('success','验证通过，正在返回…');emit('sliderCaptcha',{platform:4,ticket:res.ticket,randstr:res.randstr});}else{fail('verification_failed');}}
var script=document.createElement('script');script.src='https://turing.captcha.qcloud.com/TJCaptcha.js';script.async=true;
script.onerror=function(){fail('script_load_failed');};script.onload=function(){if(done)return;clearTimeout(timer);try{captcha=new TencentCaptcha('191544327',callback,{needFeedBack:false});state('ready','请在弹出的窗口中完成拼图');captcha.show();}catch(error){fail('initialization_failed');}};
document.getElementById('cancel').onclick=function(){emit('dismiss');if(captcha)captcha.destroy();};
window.addEventListener('pagehide',function(){done=true;clearTimeout(timer);if(captcha)captcha.destroy();});
document.head.appendChild(script);
})();
</script>
</body>
</html>
`
const SliderScene = "nc_register_h5"

type SliderSession struct {
	mu                                          sync.Mutex
	phone, id, current, lightSource, lightNonce string
	deadline                                    time.Time
	clock                                       func() time.Time
	proof                                       map[string]any
}

func NewSliderSession(phone string) (*SliderSession, error) {
	if !regexp.MustCompile(`^[0-9]{11}$`).MatchString(phone) {
		return nil, fmt.Errorf("invalid phone")
	}
	b := make([]byte, 24)
	if _, e := rand.Read(b); e != nil {
		return nil, e
	}
	return &SliderSession{phone: phone, id: hex.EncodeToString(b), current: "pending", deadline: time.Now().Add(300 * time.Second), clock: time.Now}, nil
}
func (s *SliderSession) statusLocked() string {
	if (s.current == "pending" || s.current == "verified") && !s.clock().Before(s.deadline) {
		s.current = "expired"
		s.proof = nil
	}
	return s.current
}
func (s *SliderSession) Status() string { s.mu.Lock(); defer s.mu.Unlock(); return s.statusLocked() }
func (s *SliderSession) String() string { return "SliderSession(status=" + s.Status() + ")" }
func (s *SliderSession) Descriptor() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return map[string]any{"id": s.id, "url": SliderPageURL + "?appkey=" + SliderAppkey + "&scene=" + SliderScene, "bridge_name": "spBridge", "status": s.statusLocked()}
}
func (s *SliderSession) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.statusLocked() == "pending" || s.current == "verified" {
		s.current = "cancelled"
		s.proof = nil
	}
}
func (s *SliderSession) PrepareLightweight(sourceURL string) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.statusLocked() != "pending" || s.lightSource != "" {
		return nil, fmt.Errorf("create a fresh slider session")
	}
	native := sourceURL == "chery-captcha://local/slider.html" || sourceURL == "https://appassets.androidplatform.net/assets/chery_slider.html" || sourceURL == "resource://rawfile/chery_slider.html"
	loop := regexp.MustCompile(`^http://127\.0\.0\.1:[1-9][0-9]{0,4}/chery_slider\.html$`).MatchString(sourceURL)
	if loop {
		u, _ := url.Parse(sourceURL)
		port, _ := strconv.Atoi(u.Port())
		loop = port >= 1 && port <= 65535
	}
	if !native && !loop {
		return nil, fmt.Errorf("invalid local page source")
	}
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		return nil, e
	}
	nonce := hex.EncodeToString(b)
	s.lightSource = sourceURL
	s.lightNonce = nonce
	sourceJSON, _ := json.Marshal(sourceURL)
	nonceJSON, _ := json.Marshal(nonce)
	script := "if(window.top===window&&location.href===" + string(sourceJSON) + "){window.__CHERY_SLIDER_NONCE__=" + string(nonceJSON) + ";}"
	return map[string]any{"html": strings.Replace(lightweightSliderHTML, "__SDK_SLIDER_NONCE__", nonce, 1), "source_url": sourceURL, "bootstrap_script": script}, nil
}
func (s *SliderSession) AcceptMessage(message, sourceURL string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	bad := func() (string, error) { return "", fmt.Errorf("invalid slider message, source or state") }
	if s.statusLocked() != "pending" {
		return bad()
	}
	u, e := url.Parse(sourceURL)
	if (s.lightSource != "" && sourceURL != s.lightSource) || (s.lightSource == "" && (e != nil || u.Scheme != "https" || !strings.EqualFold(u.Hostname(), "hybrid-sapp.chery.cn") || (u.Port() != "" && u.Port() != "443") || u.User != nil || u.Path != "/pages/switch/indexTX")) || len(message) > 32768 {
		return bad()
	}
	var root map[string]any
	if json.Unmarshal([]byte(message), &root) != nil || root == nil {
		return bad()
	}
	if s.lightSource != "" {
		if root["bridge_nonce"] != s.lightNonce {
			return bad()
		}
		if root["method"] == "sliderError" {
			s.current = "cancelled"
			return bad()
		}
	}
	if root["method"] == "dismiss" {
		s.current = "cancelled"
		s.proof = nil
		return "cancelled", nil
	}
	if root["method"] != "sliderCaptcha" {
		return "ignored", nil
	}
	p, ok := root["data"].(map[string]any)
	if !ok || p["platform"] != float64(4) {
		return bad()
	}
	for key, limit := range map[string]int{"ticket": 16384, "randstr": 1024} {
		v, ok := p[key].(string)
		if !ok || len(v) == 0 || len(v) > limit {
			return bad()
		}
		for _, c := range v {
			if c < 33 || c == 127 {
				return bad()
			}
		}
	}
	if strings.HasPrefix(p["ticket"].(string), "terror_") || strings.HasPrefix(p["ticket"].(string), "trerror_") {
		return bad()
	}
	for _, key := range []string{"ret", "errorCode"} {
		if v, ok := p[key]; ok && v != float64(0) {
			return bad()
		}
	}
	for k, v := range map[string]string{"appkey": SliderAppkey, "scene": SliderScene} {
		if actual, ok := p[k]; ok && actual != v {
			return bad()
		}
		p[k] = v
	}
	encoded, e := json.Marshal(p)
	if e != nil || len(encoded) > 32768 {
		return bad()
	}
	var proof map[string]any
	json.Unmarshal(encoded, &proof)
	s.proof = proof
	s.current = "verified"
	return "verified", nil
}
func (s *SliderSession) Consume(phone string) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if phone != s.phone || s.statusLocked() != "verified" || s.proof == nil {
		return nil, fmt.Errorf("slider result unavailable for this request")
	}
	p := s.proof
	s.proof = nil
	s.current = "consumed"
	return p, nil
}
func (c *Client) SendSMSCodeWithSlider(ctx context.Context, phone string, s *SliderSession) (any, error) {
	if s == nil {
		return nil, fmt.Errorf("slider required")
	}
	p, e := s.Consume(phone)
	if e != nil {
		return nil, e
	}
	return c.SendSMSCode(ctx, phone, p)
}
