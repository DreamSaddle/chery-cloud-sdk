import copy
import json
from pathlib import Path
import unittest
from chery_vehicle_sdk import VehicleState, vehicle_energy
class EnergyTests(unittest.TestCase):
    def test_shared_vectors_and_summary(self):
        cases=json.loads(Path(__file__).with_name('energy_vectors.json').read_text())['cases']
        for row in cases:
            with self.subTest(row['name']):
                raw=copy.deepcopy(row['state']);s=VehicleState(raw)
                self.assertEqual(s.energy,row['expected'])
                self.assertEqual(vehicle_energy(raw),row['expected'])
                summary=s.summary()
                for k,v in row['expected'].items():self.assertEqual(summary[k],v)
                self.assertEqual(raw,row['state'])
    def test_existing_fuel_fields_not_retyped(self):
        s=VehicleState({'oilSurplus':'49','mileageSurplus':'621','electricitySurplus':'0'})
        self.assertEqual(s.summary()['fuel_percent'],'49')
        self.assertEqual(s.summary()['remaining_range'],'621')
        self.assertEqual(s.summary()['battery_percent'],0)
        self.assertEqual(s.to_dict()['electricitySurplus'],'0')
    def test_nonfinite_values(self):
        for n in [float('nan'),float('inf'),float('-inf'),10**1000]:
            self.assertEqual(vehicle_energy({'electricitySurplus':n,'electricitymileage':n}),{'battery_percent':None,'electric_range':None})
