<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
/** A human-verification UI session, not a CAPTCHA solver or server-side validity assertion. */
final class SliderSession {
 public const PAGE_URL='https://hybrid-sapp.chery.cn/pages/switch/indexTX';public const APPKEY='FFFF0000000001824788';public const SCENE='nc_register_h5';
 private const LIGHTWEIGHT_HTML='<!doctype html>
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
(function(){\'use strict\';
var nonce=window.__CHERY_SLIDER_NONCE__||\'__SDK_SLIDER_NONCE__\';
var status=document.getElementById(\'status\'),captcha=null,done=false;
function state(mode,text){document.body.setAttribute(\'data-state\',mode);status.textContent=text;}
function emit(method,data){if(done)return;done=true;clearTimeout(timer);var bridge=window.spBridge;if(!bridge||typeof bridge.postMessage!==\'function\'){state(\'error\',\'验证连接中断，请关闭后重试\');return;}bridge.postMessage(JSON.stringify({method:method,data:data||{},bridge_nonce:nonce}));}
function fail(reason){state(\'error\',\'暂时无法完成验证，请返回后重试\');emit(\'sliderError\',{reason:reason});}
var timer=setTimeout(function(){fail(\'load_timeout\');},20000);
if(!nonce||nonce===\'__SDK_SLIDER_NONCE__\'){clearTimeout(timer);state(\'error\',\'验证未能准备好，请返回后重试\');return;}
function callback(res){if(done)return;if(res.ret===2){emit(\'dismiss\');return;}if(res.ret===0&&(res.errorCode===undefined||res.errorCode===0)&&typeof res.ticket===\'string\'&&res.ticket.length>0&&!/^(?:t|tr)error_/.test(res.ticket)&&typeof res.randstr===\'string\'&&res.randstr.length>0){state(\'success\',\'验证通过，正在返回…\');emit(\'sliderCaptcha\',{platform:4,ticket:res.ticket,randstr:res.randstr});}else{fail(\'verification_failed\');}}
var script=document.createElement(\'script\');script.src=\'https://turing.captcha.qcloud.com/TJCaptcha.js\';script.async=true;
script.onerror=function(){fail(\'script_load_failed\');};script.onload=function(){if(done)return;clearTimeout(timer);try{captcha=new TencentCaptcha(\'191544327\',callback,{needFeedBack:false});state(\'ready\',\'请在弹出的窗口中完成拼图\');captcha.show();}catch(error){fail(\'initialization_failed\');}};
document.getElementById(\'cancel\').onclick=function(){emit(\'dismiss\');if(captcha)captcha.destroy();};
window.addEventListener(\'pagehide\',function(){done=true;clearTimeout(timer);if(captcha)captcha.destroy();});
document.head.appendChild(script);
})();
</script>
</body>
</html>
';
 private ?string $lightSource=null;private ?string $lightNonce=null;
 private string $current='pending';private ?array $proof=null;private float $deadline;private string $id;private \Closure $clock;
 public function __construct(private string $phone,?\Closure $clock=null){if(!preg_match('/^[0-9]{11}$/D',$phone)){throw new SdkException('Invalid phone');}$this->clock=$clock??static fn()=>hrtime(true)/1e9;$this->deadline=($this->clock)()+300;$this->id=bin2hex(random_bytes(24));}
 public function status():string{if(in_array($this->current,['pending','verified'],true)&&($this->clock)()>=$this->deadline){$this->current='expired';$this->proof=null;}return $this->current;}
 public function __debugInfo():array{return ['status'=>$this->status()];}
 public function descriptor():array{return ['id'=>$this->id,'url'=>self::PAGE_URL.'?appkey='.self::APPKEY.'&scene='.self::SCENE,'bridge_name'=>'spBridge','status'=>$this->status()];}
 public function cancel():void{if(in_array($this->status(),['pending','verified'],true)){$this->current='cancelled';$this->proof=null;}}
 public function prepareLightweight(string $sourceURL):array{
  if($this->status()!=='pending'||$this->lightSource!==null){throw new SdkException('Create a fresh slider session');}
  $native=['chery-captcha://local/slider.html','https://appassets.androidplatform.net/assets/chery_slider.html','resource://rawfile/chery_slider.html'];
  $loop=preg_match('~^http://127\.0\.0\.1:[1-9][0-9]{0,4}/chery_slider\.html$~D',$sourceURL)&&parse_url($sourceURL,PHP_URL_PORT)!==false;
  if(!in_array($sourceURL,$native,true)&&!$loop){throw new SdkException('Invalid local page source');}
  $nonce=bin2hex(random_bytes(32));$this->lightSource=$sourceURL;$this->lightNonce=$nonce;
  $script='if(window.top===window&&location.href==='.json_encode($sourceURL).'){window.__CHERY_SLIDER_NONCE__='.json_encode($nonce).';}';
  $html=preg_replace('/__SDK_SLIDER_NONCE__/', $nonce,self::LIGHTWEIGHT_HTML,1);
  return ['html'=>$html,'source_url'=>$sourceURL,'bootstrap_script'=>$script];
 }
 public function acceptMessage(string $message,string $sourceURL):string{
  if($this->status()!=='pending'){throw new SdkException('Slider is not pending');}$u=parse_url($sourceURL);if(($this->lightSource!==null ? $sourceURL!==$this->lightSource : (!$u||($u['scheme']??'')!=='https'||strtolower($u['host']??'')!=='hybrid-sapp.chery.cn'||(isset($u['port'])&&$u['port']!==443)||isset($u['user'])||isset($u['pass'])||($u['path']??'')!=='/pages/switch/indexTX'))||strlen($message)>32768){throw new SdkException('Invalid slider message source');}
  try{$root=json_decode($message,false,512,JSON_THROW_ON_ERROR);}catch(\Throwable){throw new SdkException('Invalid slider message');}if(!$root instanceof \stdClass){throw new SdkException('Invalid slider envelope');}$method=$root->method??null;if($this->lightSource!==null){if(!is_string($root->bridge_nonce??null)||!hash_equals($this->lightNonce,$root->bridge_nonce)){throw new SdkException('Invalid bridge nonce');}if($method==='sliderError'){$this->cancel();throw new SdkException('Verification component failed');}}if($method==='dismiss'){$this->cancel();return 'cancelled';}if($method!=='sliderCaptcha'){return 'ignored';}
  if(!(($root->data??null) instanceof \stdClass)){throw new SdkException('Invalid slider result');}$p=(array)$root->data;if((!is_int($p['platform']??null)&&!is_float($p['platform']??null))||$p['platform']!=4){throw new SdkException('Invalid slider platform');}
  foreach(['ticket'=>16384,'randstr'=>1024] as $k=>$limit){$v=$p[$k]??null;if(!is_string($v)||$v===''||strlen($v)>$limit||preg_match('/[\x00-\x20\x7f]/',$v)){throw new SdkException('Invalid slider proof');}}
  if(str_starts_with($p['ticket'],'terror_')||str_starts_with($p['ticket'],'trerror_')){throw new SdkException('Slider failed to load');}foreach(['ret','errorCode'] as $k){if(array_key_exists($k,$p)&&((!is_int($p[$k])&&!is_float($p[$k]))||$p[$k]!=0)){throw new SdkException('Slider did not complete');}}
  foreach(['appkey'=>self::APPKEY,'scene'=>self::SCENE] as $k=>$v){if(array_key_exists($k,$p)&&$p[$k]!==$v){throw new SdkException('Slider context mismatch');}$p[$k]=$v;}
  if(strlen(json_encode($p,JSON_THROW_ON_ERROR))>32768){throw new SdkException('Slider result too large');}$this->proof=$p;$this->current='verified';return 'verified';
 }
 public function consume(string $phone):array{if($phone!==$this->phone||$this->status()!=='verified'||$this->proof===null){throw new SdkException('Slider result unavailable for this request');}$p=$this->proof;$this->proof=null;$this->current='consumed';return $p;}
}
