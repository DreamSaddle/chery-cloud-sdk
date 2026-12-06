<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
// Generated from protocol/controls.json.
final class ControlAPI {
 public function __construct(private Client $client) {}
 public function air(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('air',$params,$vin,$allowUnverified);}
 public function airAppointmentControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('air_appointment_control',$params,$vin,$allowUnverified);}
 public function appointmentTravel(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('appointment_travel',$params,$vin,$allowUnverified);}
 public function backLockControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('back_lock_control',$params,$vin,$allowUnverified);}
 public function batteryAppointmentControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('battery_appointment_control',$params,$vin,$allowUnverified);}
 public function batteryEqual(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('battery_equal',$params,$vin,$allowUnverified);}
 public function batteryPackHeat(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('battery_pack_heat',$params,$vin,$allowUnverified);}
 public function chargeAppointControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('charge_appoint_control',$params,$vin,$allowUnverified);}
 public function chargeDepthControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('charge_depth_control',$params,$vin,$allowUnverified);}
 public function chargeStartStopControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('charge_start_stop_control',$params,$vin,$allowUnverified);}
 public function chargingFlapControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('charging_flap_control',$params,$vin,$allowUnverified);}
 public function chargingGunControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('charging_gun_control',$params,$vin,$allowUnverified);}
 public function coolingControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('cooling_control',$params,$vin,$allowUnverified);}
 public function eagleEye(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('eagle_eye',$params,$vin,$allowUnverified);}
 public function eagleEyeFindCar(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('eagle_eye_find_car',$params,$vin,$allowUnverified);}
 public function engine(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('engine',$params,$vin,$allowUnverified);}
 public function findCar(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('find_car',$params,$vin,$allowUnverified);}
 public function fridgeDoor(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('fridge_door',$params,$vin,$allowUnverified);}
 public function frontTrunkControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('front_trunk_control',$params,$vin,$allowUnverified);}
 public function frontWindshield(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('front_windshield',$params,$vin,$allowUnverified);}
 public function frunkControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('frunk_control',$params,$vin,$allowUnverified);}
 public function gloveBoxControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('glove_box_control',$params,$vin,$allowUnverified);}
 public function heatingControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('heating_control',$params,$vin,$allowUnverified);}
 public function lionOta(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('lion_ota',$params,$vin,$allowUnverified);}
 public function lock(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('lock',$params,$vin,$allowUnverified);}
 public function lowBeamControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('low_beam_control',$params,$vin,$allowUnverified);}
 public function otaUpgrade(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('ota_upgrade',$params,$vin,$allowUnverified);}
 public function otaUpgradePlan(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('ota_upgrade_plan',$params,$vin,$allowUnverified);}
 public function petMode(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('pet_mode',$params,$vin,$allowUnverified);}
 public function quickGoHome(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('quick_go_home',$params,$vin,$allowUnverified);}
 public function rearWindowDefrosting(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('rear_window_defrosting',$params,$vin,$allowUnverified);}
 public function receiveVisitors(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('receive_visitors',$params,$vin,$allowUnverified);}
 public function refrigeratorControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('refrigerator_control',$params,$vin,$allowUnverified);}
 public function seat(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('seat',$params,$vin,$allowUnverified);}
 public function sentinelBooking(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('sentinel_booking',$params,$vin,$allowUnverified);}
 public function sentinelMode(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('sentinel_mode',$params,$vin,$allowUnverified);}
 public function steeringWheelControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('steering_wheel_control',$params,$vin,$allowUnverified);}
 public function sunShadeControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('sun_shade_control',$params,$vin,$allowUnverified);}
 public function sunroof(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('sunroof',$params,$vin,$allowUnverified);}
 public function supplyPowerSupply(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('supply_power_supply',$params,$vin,$allowUnverified);}
 public function tailgate(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('tailgate',$params,$vin,$allowUnverified);}
 public function theftRemind(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('theft_remind',$params,$vin,$allowUnverified);}
 public function vehicleInspection(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('vehicle_inspection',$params,$vin,$allowUnverified);}
 public function vehicleLocation(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('vehicle_location',$params,$vin,$allowUnverified);}
 public function vehicleStandby(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('vehicle_standby',$params,$vin,$allowUnverified);}
 public function vehicleStandbyReservation(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('vehicle_standby_reservation',$params,$vin,$allowUnverified);}
 public function vehicleStartControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('vehicle_start_control',$params,$vin,$allowUnverified);}
 public function vehicleTempStart(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('vehicle_temp_start',$params,$vin,$allowUnverified);}
 public function vehicleUdpAwaken(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('vehicle_udp_awaken',$params,$vin,$allowUnverified);}
 public function voltage(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('voltage',$params,$vin,$allowUnverified);}
 public function warmPower(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('warm_power',$params,$vin,$allowUnverified);}
 public function welcomeLightControl(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('welcome_light_control',$params,$vin,$allowUnverified);}
 public function window(array $params=[],?string $vin=null,bool $allowUnverified=false): CommandTicket {return $this->client->submitUnverified('window',$params,$vin,$allowUnverified);}
}
