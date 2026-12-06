import unittest,json
from pathlib import Path
from chery_vehicle_sdk import vehicle_health
class VehicleHealthTests(unittest.TestCase):
    def subset(self,expected,actual):
        if isinstance(expected,dict):
            for k,v in expected.items():self.assertIn(k,actual);self.subset(v,actual[k])
        elif isinstance(expected,list):
            self.assertEqual(len(expected),len(actual))
            for e,a in zip(expected,actual):self.subset(e,a)
        else:self.assertEqual(expected,actual)
    def test_shared_vectors(self):
        f=json.loads(Path(__file__).with_name('vehicle_health_vectors.json').read_text())
        for c in f['valid']:
            with self.subTest(c=c):
                original=json.dumps(c['raw']);self.subset(c['expected'],vehicle_health(c['raw'],c['protocol'],c['mapping']));self.assertEqual(original,json.dumps(c['raw']))
        for c in f['invalid']:
            with self.subTest(c=c),self.assertRaises(ValueError):vehicle_health(c['raw'],c['protocol'],c['mapping'])
