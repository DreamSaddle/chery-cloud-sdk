import Foundation
import XCTest
@testable import CheryVehicleSDK

private actor JetourReadFake: HTTPTransport {
  let config: JSON
  let rsaAuth: String
  let key: Data
  var list: JSON
  var state: JSON
  var routes: [String] = []
  var tokens: [String] = []
  var routeOverride: String?
  var code = "200"
  init(old: JSON, vectors: JSON) throws {
    config = .object(["base_url":.string("https://jetour.mychery.com:86"),"app_id":.string("fixture-app"),
      "app_secret":.string("fixture-secret"),"public_key_base64":old["public_key_base64"]])
    rsaAuth = old["auth"].text
    let auth = try STSP.recover(rsaAuth,config:config)
    key = STSP.aesKey(auth["aesKey"].text)
    list = vectors["vehicles"]["input"]; state = vectors["state"]["input"]
  }
  func setList(_ value: JSON) { list = value }
  func setState(_ value: JSON) { state = value }
  func setEnvelope(route: String?, code: String = "200") { routeOverride = route; self.code = code }
  func snapshot() -> ([String],[String]) { (routes,tokens) }
  func request(method: String,url: URL,headers: [String:String],body: String?,timeout: TimeInterval) async throws -> HTTPResponse {
    let path = url.path
    XCTAssertEqual(method,"POST"); XCTAssertEqual(url.host,"jetour.mychery.com"); XCTAssertEqual(url.port,86)
    XCTAssertEqual(headers["tenantId"],"jetour"); XCTAssertEqual(headers["channelCode"],"jetour")
    XCTAssertEqual(headers["X-BIZ-BRAND"],"jetour")
    routes.append(path); tokens.append(headers["Access_token"] ?? "")
    let envelope = try JSON.parse(body!)
    XCTAssertEqual(envelope["apiCode"],.string(path))
    XCTAssertEqual(envelope["randomstr"].text.count,32)
    XCTAssertNotNil(envelope["randomstr"].text.range(of:"^[a-f0-9]{32}$",options:.regularExpression))
    let payload: JSON
    let encoded: String
    if path.hasSuffix("sdkAuth") { encoded = rsaAuth }
    else {
      let raw = try STSP.aes(Data(base64Encoded:envelope["body"].text)!,key:key,encrypt:false)
      let request = try JSON.parse(String(decoding:raw,as:UTF8.self))
      XCTAssertEqual(request["userId"],.string("synthetic-auth-user"))
      if path.hasSuffix("queryBindList") { XCTAssertEqual(request["brandCode"],.string("JETOUR")); payload = list }
      else if path.hasSuffix("queryVehStatusEV") { payload = state }
      else if path.hasSuffix("getVehFuns") { payload = .object(["vin":request["vin"],"funs":.array([])]) }
      else { XCTFail("Unexpected route"); throw CheryError.unsupported }
      encoded = try STSP.aes(Data(payload.compact().utf8),key:key,encrypt:true).base64EncodedString()
    }
    return HTTPResponse(status:200,body:try JSON.object(["status":.string("SUCCEED"),"errorCode":.string(code),
      "apiCode":.string(routeOverride ?? "/jetour.mychery.com:86"+path),"body":.string(encoded)]).compact())
  }
}

final class JetourSTSPTests: XCTestCase {
  private func fixture(_ name: String) throws -> JSON {
    try JSON.parse(String(contentsOf:Bundle.module.url(forResource:name,withExtension:"json")!))
  }
  private func transport() throws -> JetourReadFake { try JetourReadFake(old:fixture("stsp_vectors"),vectors:fixture("jetour_stsp_vectors")) }
  func testSharedJavaCryptoAndStrictStateVectors() throws {
    let vectors = try fixture("jetour_stsp_vectors")
    for vector in vectors["crypto"].array! {
      let fields = vector["fields"].object!.mapValues(\.text)
      XCTAssertEqual(JetourSTSPClient.signature(fields,secret:vector["appSecret"].text),vector["signature"].text)
      let key = STSP.aesKey(vector["aesKeyInput"].text)
      XCTAssertEqual(key.map { String(format:"%02x",$0) }.joined(),vector["sessionKeyHex"].text)
      XCTAssertEqual(try STSP.aes(Data(vector["plainJson"].text.utf8),key:key,encrypt:true).base64EncodedString(),vector["encryptedBody"].text)
    }
    let merged = try JetourSTSPClient.mergeVehicles(vectors["vehicles"]["input"])
    XCTAssertEqual(merged.map { $0["vin"] },vectors["vehicles"]["expectedVINs"].array!)
    XCTAssertEqual(merged.map { $0["jetourListSources"] },vectors["vehicles"]["sources"].array!)
    let state = try JetourSTSPClient.normalizeState(vectors["state"]["input"],vin:"LVVTEST0000000001")
    for (key,expected) in vectors["state"]["expected"].object! { XCTAssertEqual(state[key],expected,key) }
    XCTAssertEqual(try JetourSTSPClient.normalizeState(.object(["vin":.string("LVVTEST0000000001"),"lockParameter":.bool(false)]),vin:"LVVTEST0000000001")["doorLock"],.string("1"))
  }
  func testAuthenticationDiscoveryStateAndPermissionsUseIndependentJetourProfile() async throws {
    let http = try transport(), config = http.config
    let client = try JetourSTSPClient(sdkToken:"fixture-token",deviceId:"stable-device",transport:http,configuration:config)
    let auth = try await client.sdkAuth()
    XCTAssertEqual(auth.object?.keys.sorted(),["userId"])
    let vehicles = try await client.vehicles(); XCTAssertEqual(vehicles.count,2)
    // Fake initially has the first VIN: mismatch must fail, not normalize another vehicle.
    do { _ = try await client.state(vin:"LVVTEST0000000002"); XCTFail() } catch CheryError.protocolError {}
  }
  func testStateSequenceAndCredentialReplacement() async throws {
    let http = try transport(), config = http.config
    let client = try JetourSTSPClient(sdkToken:"fixture-token",deviceId:"stable-device",transport:http,configuration:config)
    let state = try await client.state(vin:"LVVTEST0000000001")
    XCTAssertEqual(state["doorLock"],.string("0"))
    let permissions = try await client.permissions(vin:"LVVTEST0000000002")
    XCTAssertEqual(permissions["vin"],.string("LVVTEST0000000002"))
    var snapshot = await http.snapshot()
    XCTAssertEqual(snapshot.0.filter { $0.hasSuffix("sdkAuth") }.count,1)
    XCTAssertEqual(snapshot.0.filter { $0.hasSuffix("queryBindList") }.count,2)
    try await client.updateCredentials(sdkToken:"fixture-next",deviceId:"next-device")
    _ = try await client.vehicles()
    snapshot = await http.snapshot()
    XCTAssertEqual(snapshot.0.filter { $0.hasSuffix("sdkAuth") }.count,2)
    XCTAssertEqual(Array(snapshot.1.suffix(2)),["fixture-next","fixture-next"])
  }
  func testEmptyListNeverForcesVINAndWrongRouteAndErrorCodeFailClosed() async throws {
    let http = try transport(), config = http.config
    await http.setList(.object(["bindDtos":.array([]),"grantDtos":.array([])]))
    let client = try JetourSTSPClient(sdkToken:"fixture-token",deviceId:"stable-device",transport:http,configuration:config)
    do { _ = try await client.state(vin:"LVVTEST0000000001"); XCTFail() } catch CheryError.authentication {}
    let emptySnapshot = await http.snapshot(); XCTAssertEqual(emptySnapshot.0.count,2)
    await http.setEnvelope(route:"/different/route")
    do { _ = try await client.vehicles(); XCTFail() } catch CheryError.protocolError {}
    await http.setEnvelope(route:nil,code:"503")
    do { _ = try await client.vehicles(); XCTFail() } catch let error as STSPError { XCTAssertEqual(error.code,"503") }
    XCTAssertThrowsError(try JetourSTSPClient.mergeVehicles(.object(["bindDtos":.array([.object(["vin":.string("wrong")])])])) )
  }
  func testStrictRSARejectsMalformedRepresentatives() throws {
    let old = try fixture("stsp_vectors")
    let config: JSON = .object(["public_key_base64":old["public_key_base64"]])
    XCTAssertEqual(try JetourSTSPClient.recoverAuthentication(Data(base64Encoded:old["auth"].text)!,configuration:config)["userId"],.string("synthetic-auth-user"))
    for bad in [Data(),Data([0]),Data(repeating:255,count:256),Data(repeating:0,count:256)] {
      XCTAssertThrowsError(try JetourSTSPClient.recoverAuthentication(bad,configuration:config))
    }
  }
  func testAccountAndNativeListAmbiguitiesFailClosed() async throws {
    XCTAssertEqual(try JetourSTSPClient.normalizeUserID(.number(42)),"42")
    let invalidValues: [JSON] = [.bool(true),.null,.number(-1),.number(1.5),.number(9_007_199_254_740_992),.string("user\n")]
    for invalid in invalidValues { XCTAssertThrowsError(try JetourSTSPClient.normalizeUserID(invalid)) }
    let vectors = try fixture("jetour_stsp_vectors")
    let row = vectors["vehicles"]["input"]["bindDtos"].array![0]
    XCTAssertThrowsError(try JetourSTSPClient.mergeVehicles(.object(["bindDtos":.array([row,row]),"grantDtos":.array([])])))
    let http = try transport(), config = http.config
    var list = vectors["vehicles"]["input"].object!; list["userId"] = .string("wrong-account")
    await http.setList(.object(list))
    let client = try JetourSTSPClient(sdkToken:"fixture-token",deviceId:"stable-device",transport:http,configuration:config)
    do { _ = try await client.vehicles(); XCTFail() } catch CheryError.protocolError {}
    let snapshot = await http.snapshot(); XCTAssertFalse(snapshot.0.contains { $0.hasSuffix("queryVehStatusEV") })
  }
}
