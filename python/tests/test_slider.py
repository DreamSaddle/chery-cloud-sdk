import json, unittest
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
from chery_vehicle_sdk import SliderSession, SliderVerificationError, CheryClient
V=json.loads((Path(__file__).resolve().parents[2]/'protocol/slider_vectors.json').read_text())
class SliderTests(unittest.TestCase):
    def verified(self,clock=lambda:0):
        s=SliderSession(V['phone'],clock=clock); c=V['cases'][0]; s.accept_message(c['message'],c['source']); return s
    def test_shared_vectors(self):
        for c in V['cases']:
            with self.subTest(c['name']):
                s=SliderSession(V['phone'])
                if c['result']=='error':
                    with self.assertRaises(SliderVerificationError):s.accept_message(c['message'],c['source'])
                    self.assertEqual(s.status,'pending')
                else:self.assertEqual(s.accept_message(c['message'],c['source']),c['result'])
    def test_binding_one_use_and_expiry(self):
        now=[0];s=self.verified(lambda:now[0]);self.assertNotIn(V['phone'],json.dumps(s.descriptor()))
        with self.assertRaises(SliderVerificationError):s.consume(V['other_phone'])
        p=s.consume(V['phone']);self.assertEqual(p['appkey'],'FFFF0000000001824788');self.assertTrue(p['extra']['enabled'])
        with self.assertRaises(SliderVerificationError):s.consume(V['phone'])
        s=self.verified(lambda:now[0]);now[0]=300
        with self.assertRaises(SliderVerificationError):s.consume(V['phone'])
        self.assertEqual(s.status,'expired')
        s=self.verified();s.cancel();self.assertEqual(s.status,'cancelled')
    def test_concurrent_consume_one_winner(self):
        s=self.verified()
        def consume(_):
            try:s.consume(V['phone']);return 1
            except SliderVerificationError:return 0
        with ThreadPoolExecutor(max_workers=8) as pool:self.assertEqual(sum(pool.map(consume,range(20))),1)
    def test_explicit_sms_only_and_uncertainty_consumes(self):
        class Sender:
            calls=0
            def send_sms_code(self,phone,slide_verify_param):self.calls+=1;raise RuntimeError('synthetic transport failure')
        sender=Sender();s=self.verified();self.assertEqual(sender.calls,0)
        with self.assertRaises(RuntimeError):CheryClient.send_sms_code_with_slider(sender,V['phone'],s)
        with self.assertRaises(SliderVerificationError):CheryClient.send_sms_code_with_slider(sender,V['phone'],s)
        self.assertEqual(sender.calls,1)

class LightweightTests(unittest.TestCase):
    def vectors(self):return json.loads((Path(__file__).resolve().parents[2]/'protocol/slider_lightweight_vectors.json').read_text())
    def prepare(self,source=None):
        import re
        v=self.vectors();s=SliderSession(v['phone']);source=source or v['loopback_source'];page=s.prepare_lightweight(source)
        nonce=re.search(r'window.__CHERY_SLIDER_NONCE__="([^"]+)";',page['bootstrap_script']).group(1)
        return s,page,nonce
    def message(self,nonce,method='sliderCaptcha'):
        return json.dumps({'method':method,'data':self.vectors()['proof'],'bridge_nonce':nonce})
    def test_bound_source_nonce_and_consumption(self):
        v=self.vectors()
        for source in v['native_sources']+[v['loopback_source']]:
            s,page,nonce=self.prepare(source);self.assertNotIn(v['phone'],page['html']);self.assertIn(nonce,page['html'])
            with self.assertRaises(SliderVerificationError):s.accept_message(self.message('wrong'),source)
            with self.assertRaises(SliderVerificationError):s.accept_message(self.message(nonce),'https://hybrid-sapp.chery.cn/pages/switch/indexTX')
            self.assertEqual(s.accept_message(self.message(nonce),source),'verified');proof=s.consume(v['phone']);self.assertNotIn('bridge_nonce',proof)
            with self.assertRaises(SliderVerificationError):s.consume(v['phone'])
    def test_invalid_sources_rebind_stale_and_expiry(self):
        v=self.vectors()
        for source in v['invalid_sources']:
            with self.assertRaises(SliderVerificationError):SliderSession(v['phone']).prepare_lightweight(source)
        s,page,nonce=self.prepare();other,_,other_nonce=self.prepare()
        with self.assertRaises(SliderVerificationError):s.prepare_lightweight(v['loopback_source'])
        with self.assertRaises(SliderVerificationError):other.accept_message(self.message(nonce),v['loopback_source'])
        for method in ['dismiss','sliderError']:
            s,_,nonce=self.prepare()
            try:s.accept_message(self.message(nonce,method),v['loopback_source'])
            except SliderVerificationError:pass
            self.assertEqual(s.status,'cancelled')
        now=[0];s=SliderSession(v['phone'],clock=lambda:now[0]);s.prepare_lightweight(v['loopback_source']);now[0]=300
        with self.assertRaises(SliderVerificationError):s.prepare_lightweight(v['loopback_source'])
