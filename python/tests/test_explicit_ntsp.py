import unittest
from chery_vehicle_sdk import BusinessError, ProtocolError, UnsupportedFeature
from test_sdk import client_for, Response, VIN


class ExplicitNTSPTests(unittest.TestCase):
    def test_app_token_can_exchange_sdk_before_explicit_read(self):
        def handler(method, url, kw):
            if url.endswith('/getTspSdkToken'):
                return Response({'status': 200, 'data': {'sdk_token': 'synthetic-swapped-sdk', 'userId': 'test-user'}})
            self.assertTrue(url.endswith('/asd/v1/rt/data'))
            self.assertEqual(kw['headers']['Authorization'], 'synthetic-swapped-sdk')
            return Response({'code': '000000', 'body': {'vin': VIN}})
        c, http = client_for(handler)
        c.session.sdk = {}
        c.session.app = {'accessToken': 'synthetic-qq-app-token'}
        c.read_ntsp_state(VIN)
        self.assertEqual(len(http.calls), 2)
        self.assertTrue(http.calls[0][1].endswith('/getTspSdkToken'))
        self.assertTrue(http.calls[1][1].endswith('/asd/v1/rt/data'))

    def test_reads_state_without_vehicle_discovery(self):
        def handler(method, url, kw):
            self.assertTrue(url.endswith('/asd/v1/rt/data'))
            self.assertEqual(kw['json'], {'vin': VIN})
            self.assertEqual(kw['headers']['Authorization'], 'synthetic-sdk')
            return Response({'code': '000000', 'body': {'vin': VIN, 'electricitySurplus': '41'}})
        c, http = client_for(handler)
        state = c.read_ntsp_state(VIN)
        self.assertIsNotNone(state)
        self.assertEqual(len(http.calls), 1)

    def test_rejects_bad_vin_writes_and_conflicting_vin_before_network(self):
        c, http = client_for(lambda *args: self.fail('No network expected'))
        for vin in ['', VIN.lower(), 'I' * 17, VIN + '\n', None]:
            with self.assertRaises(ValueError): c.read_ntsp_state(vin)
        with self.assertRaises(UnsupportedFeature):
            c.query_ntsp_vehicle(VIN, '/asd/v1/vehicle/control/lock')
        with self.assertRaises(ValueError):
            c.query_ntsp_vehicle(VIN, '/asd/v1/rt/data', {'vin': 'L' * 17})
        self.assertEqual(http.calls, [])

    def test_response_binding_and_server_denial(self):
        c, http = client_for(lambda *args: Response({'code': '000000', 'body': {'vin': 'L' * 17}}))
        with self.assertRaises(ProtocolError): c.read_ntsp_state(VIN)
        self.assertEqual(len(http.calls), 1)
        c, http = client_for(lambda *args: Response({'code': 'A00088', 'msg': 'not bound'}))
        with self.assertRaises(BusinessError) as caught:
            c.query_ntsp_vehicle(VIN, '/asd/v1/vehicle/drive/record/last')
        self.assertEqual(caught.exception.code, 'A00088')
        self.assertEqual(caught.exception.server_message, 'not bound')
        self.assertEqual(len(http.calls), 1)
