import json
from pathlib import Path
import unittest
import requests
from chery_vehicle_sdk import qq, AuthenticationError, BusinessError, ProtocolError, TransportError
from test_sdk import client_for, Response, VIN

VECTORS = json.loads(Path(__file__).with_name('qq_login_vectors.json').read_text())


class QQLoginTests(unittest.TestCase):
    def test_qq_vehicle_authentication_and_business_failure_do_not_fallback(self):
        c,h=client_for(lambda *a: self.fail('Unexpected request'))
        c.session.app={}
        with self.assertRaises(AuthenticationError): c.qq_vehicles()
        self.assertEqual(h.calls,[])
        c,h=client_for(lambda *a: Response({'code':42,'msg':'account denied'}))
        with self.assertRaises(BusinessError) as caught: c.qq_vehicles()
        self.assertEqual(caught.exception.server_message,'account denied')
        self.assertEqual(len(h.calls),1)

    def test_qq_vehicle_discovery_is_authenticated_get_without_fallback(self):
        for rows in ([{'vinCode': VIN, 'isDefault': 1}], []):
            def handler(method, url, kw):
                self.assertEqual(method, 'GET')
                self.assertEqual(url, qq.BASE + '/iapp/appUserCar/v2/myCarList')
                self.assertNotIn('json', kw)
                self.assertEqual(kw['headers']['Authorization2'], c.session.app['accessToken'])
                self.assertNotIn('Authorization', kw['headers'])
                self.assertNotIn('x-Rc-Pwd', kw['headers'])
                return Response({'code': 0, 'data': rows})
            c, h = client_for(handler)
            self.assertEqual(c.qq_vehicles(), rows)
            self.assertEqual(len(h.calls), 1)
        for rows in (None, {}, [{'vinCode': VIN+'\n'}], [{'vin': VIN}], [None]):
            c,h=client_for(lambda *a: Response({'code':0,'data':rows}))
            with self.assertRaises(ProtocolError): c.qq_vehicles()
            self.assertEqual(len(h.calls),1)

    def test_shared_crypto_vectors(self):
        for row in VECTORS['encrypt_cases']:
            self.assertEqual(qq.encrypt_field(row['plain']), row['encrypted'])
        for row in VECTORS['requests']:
            h = qq.headers(row['path'], row['body'], VECTORS['device_id'],
                           timestamp=VECTORS['timestamp'], nonce=VECTORS['nonce'])
            self.assertEqual(h['sign'], row['sign'])
            self.assertEqual(h['url'], row['path'])

    def test_complete_login_then_automatic_sdk_exchange(self):
        def handler(method, url, kw):
            self.assertEqual(method, 'POST')
            if url.startswith(qq.BASE):
                self.assertNotIn('Authorization2', kw['headers'])
                self.assertNotIn('Authorization', kw['headers'])
                self.assertNotIn('x-Rc-Pwd', kw['headers'])
                path = url[len(qq.BASE):]
                row = next(r for r in VECTORS['requests'] if r['path'] == path)
                self.assertEqual(kw['json'], row['body'])
                if path == qq.IMAGE_PATH: return Response({'code': 0, 'data': {'imageBase64': 'aW1hZ2U='}})
                if path == qq.SMS_PATH: return Response({'code': 0, 'data': None})
                return Response({'code': 0, 'data': {'token': 'synthetic-qq-app', 'tokenExpireTime': 4102444800000, 'refreshToken': 'do-not-use-refresh'}})
            if url.endswith('/getTspSdkToken'):
                return Response({'status': 200, 'data': {'sdk_token': 'qq-swapped-sdk', 'userId': 'test-user'}})
            self.assertTrue(url.endswith('/asd/v1/rt/data'))
            self.assertEqual(kw['headers']['Authorization'], 'qq-swapped-sdk')
            return Response({'code': '000000', 'body': {'vin': VIN}})
        c, http = client_for(handler)
        old_device = c.session.device_id
        c.set_control_credential('opaque-test')
        self.assertEqual(c.qq_image_challenge(VECTORS['phone']), 'aW1hZ2U=')
        c.send_qq_sms(VECTORS['phone'], VECTORS['image_code'])
        c.login_qq_sms(VECTORS['phone'], VECTORS['code'])
        self.assertEqual(c.session.device_id, old_device)
        self.assertEqual(c.session.sdk, {})
        self.assertEqual(c._control_credential, '')
        saved = c.store.load()
        self.assertEqual(saved['phone'], VECTORS['phone'])
        self.assertNotIn('refreshToken', saved['app'])
        self.assertNotIn(VECTORS['code'], json.dumps(saved))
        c.read_ntsp_state(VIN)
        self.assertEqual(len(http.calls), 5)

    def test_failure_preserves_old_session_without_retry(self):
        c, http = client_for(lambda *a: Response({'code': 1007003007, 'msg': 'image expired'}))
        before = c.session.to_cache()
        with self.assertRaises(BusinessError) as caught:
            c.login_qq_sms(VECTORS['phone'], VECTORS['code'])
        self.assertEqual(caught.exception.server_message, 'image expired')
        self.assertEqual(c.session.to_cache(), before)
        self.assertEqual(len(http.calls), 1)
        def fail(*a): raise requests.ConnectionError('synthetic')
        c, http = client_for(fail)
        with self.assertRaises(TransportError): c.send_qq_sms(VECTORS['phone'], 'a0a0')
        self.assertEqual(len(http.calls), 1)

    def test_input_and_response_validation(self):
        c, http = client_for(lambda *a: self.fail('No request expected'))
        for phone in ['', '0' * 10, '0' * 11 + '\n']:
            with self.assertRaises(ValueError): c.qq_image_challenge(phone)
        for code in ['', '123', '1234\n', '１２３４', '1' * 9]:
            with self.assertRaises(ValueError): c.login_qq_sms(VECTORS['phone'], code)
        for answer in ['', ' ', 'x\n', 'x' * 33]:
            with self.assertRaises(ValueError): c.send_qq_sms(VECTORS['phone'], answer)
        self.assertEqual(len(http.calls), 0)
        for token in [None, '', ' ', 'bad\ntoken']:
            c, http = client_for(lambda *a: Response({'code': 0, 'data': {'token': token}}))
            before = c.session.to_cache()
            with self.assertRaises(ProtocolError): c.login_qq_sms(VECTORS['phone'], VECTORS['code'])
            self.assertEqual(c.session.to_cache(), before)

    def test_cache_failure_keeps_in_memory_session_without_login_retry(self):
        c, http = client_for(lambda *a: Response({'code': 0, 'data': {'token': 'synthetic-qq-app'}}))
        class FailingStore:
            def save(self, value): raise RuntimeError('synthetic store failure')
        c.store = FailingStore()
        c.set_control_credential('opaque-test')
        before = c.session.to_cache()
        with self.assertRaises(RuntimeError): c.login_qq_sms(VECTORS['phone'], VECTORS['code'])
        self.assertEqual(c.session.to_cache(), before)
        self.assertEqual(c._control_credential, 'opaque-test')
        self.assertEqual(len(http.calls), 1)
