package io.github.cheryvehiclesdk

import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import java.net.URL
import java.security.KeyFactory
import java.security.interfaces.RSAPublicKey
import java.security.spec.X509EncodedKeySpec
import java.util.Base64
import java.util.Locale

class JetourSTSPTest {
    private fun fixture(name: String) = JSONObject(javaClass.getResourceAsStream("/$name.json")!!.bufferedReader().use { it.readText() })
    private inner class Fake : HTTPTransport {
        val old = fixture("stsp_vectors")
        val vectors = fixture("jetour_stsp_vectors")
        val settings = JSONObject().put("base_url","https://jetour.mychery.com:86").put("app_id","fixture-app")
            .put("app_secret","fixture-secret").put("brand","chery").put("public_key_base64",old.getString("public_key_base64"))
        private val publicKey = KeyFactory.getInstance("RSA").generatePublic(X509EncodedKeySpec(Base64.getDecoder().decode(old.getString("public_key_base64")))) as RSAPublicKey
        private val auth = JSONObject(String(JetourSTSPClient.recover(Base64.getDecoder().decode(old.getString("auth")),publicKey),Charsets.UTF_8))
        private val key = JetourSTSPClient.derivedKey(auth.getString("aesKey"))
        val config = Config(JSONObject().put("stsp",settings))
        var list = vectors.getJSONObject("vehicles").getJSONObject("input")
        var state = vectors.getJSONObject("state").getJSONObject("input")
        val routes = mutableListOf<String>()
        val tokens = mutableListOf<String>()
        var routeOverride: String? = null
        var code = "200"
        override fun request(method: String,url: String,headers: Map<String,String>,body: String?,timeoutMillis: Int): HTTPResponse {
            val endpoint = URL(url); val path = endpoint.path
            assertEquals("POST",method); assertEquals("jetour.mychery.com",endpoint.host); assertEquals(86,endpoint.port)
            assertEquals("jetour",headers["tenantId"]); assertEquals("jetour",headers["channelCode"]); assertEquals("jetour",headers["X-BIZ-BRAND"])
            routes.add(path); tokens.add(headers["Access_token"] ?: "")
            val envelope = JSONObject(body!!)
            assertEquals(path,envelope.getString("apiCode"))
            assertTrue(envelope.getString("randomstr").matches(Regex("[a-f0-9]{32}")))
            val encoded = if (path.endsWith("sdkAuth")) old.getString("auth") else {
                val request = JSONObject(String(JetourSTSPClient.aes(Base64.getDecoder().decode(envelope.getString("body")),key,false),Charsets.UTF_8))
                assertEquals("synthetic-auth-user",request.getString("userId"))
                val response = when {
                    path.endsWith("queryBindList") -> { assertEquals("JETOUR",request.getString("brandCode")); list }
                    path.endsWith("queryVehStatusEV") -> state
                    path.endsWith("getVehFuns") -> JSONObject().put("vin",request.getString("vin")).put("funs",JSONArray())
                    else -> error("Unexpected route")
                }
                Base64.getEncoder().encodeToString(JetourSTSPClient.aes(response.toString().toByteArray(Charsets.UTF_8),key,true))
            }
            return HTTPResponse(200,JSONObject().put("status","SUCCEED").put("errorCode",code)
                .put("apiCode",routeOverride ?: "/jetour.mychery.com:86$path").put("body",encoded).toString())
        }
    }
    @Test fun sharedJavaCryptoAndTypedStateVectors() {
        val vectors = fixture("jetour_stsp_vectors")
        val crypto = vectors.getJSONArray("crypto")
        val oldLocale = Locale.getDefault()
        try {
            Locale.setDefault(Locale("tr","TR"))
            for (i in 0 until crypto.length()) {
                val row = crypto.getJSONObject(i); val fields = row.getJSONObject("fields")
                assertEquals(row.getString("signature"),JetourSTSPClient.signature(fields.keys().asSequence().associateWith { fields.getString(it) },row.getString("appSecret")))
                val key = JetourSTSPClient.derivedKey(row.getString("aesKeyInput"))
                assertEquals(row.getString("sessionKeyHex"),key.joinToString("") { "%02x".format(Locale.ROOT,it.toInt() and 255) })
                assertEquals(row.getString("encryptedBody"),Base64.getEncoder().encodeToString(JetourSTSPClient.aes(row.getString("plainJson").toByteArray(Charsets.UTF_8),key,true)))
            }
        } finally { Locale.setDefault(oldLocale) }
        val rows = JetourSTSPClient.mergeVehicles(vectors.getJSONObject("vehicles").getJSONObject("input"))
        assertEquals(listOf("LVVTEST0000000001","LVVTEST0000000002"),rows.map { it.getString("vin") })
        assertEquals("[\"bound\",\"granted\"]",rows[0].getJSONArray("jetourListSources").toString())
        val state = JetourSTSPClient.normalizeState(vectors.getJSONObject("state").getJSONObject("input"),"LVVTEST0000000001")
        val expected = vectors.getJSONObject("state").getJSONObject("expected")
        expected.keys().forEach { assertEquals(it,expected.get(it),state.get(it)) }
    }
    @Test fun authDiscoveryStatePermissionsAndCredentialReplacement() {
        val fake = Fake(); val client = JetourSTSPClient(fake.config,"fixture-token","stable-device",fake)
        assertEquals(setOf("userId"),client.sdkAuth().keys().asSequence().toSet())
        assertEquals(2,client.vehicles().size)
        assertEquals("0",client.state("LVVTEST0000000001").getString("doorLock"))
        assertEquals("LVVTEST0000000002",client.permissions("LVVTEST0000000002").getString("vin"))
        assertEquals(1,fake.routes.count { it.endsWith("sdkAuth") })
        assertEquals(3,fake.routes.count { it.endsWith("queryBindList") })
        assertEquals("chery",fake.config.values.getJSONObject("stsp").getString("brand"))
        client.updateCredentials("fixture-next","next-device"); client.vehicles()
        assertEquals(2,fake.routes.count { it.endsWith("sdkAuth") })
        assertEquals(listOf("fixture-next","fixture-next"),fake.tokens.takeLast(2))
    }
    @Test fun emptyListWrongVinErrorCodeAndRouteNeverProceed() {
        val fake = Fake(); fake.list = JSONObject().put("bindDtos",JSONArray()).put("grantDtos",JSONArray())
        val client = JetourSTSPClient(fake.config,"fixture-token","stable-device",fake)
        try { client.state("LVVTEST0000000001"); fail() } catch (error: CheryException) { assertEquals("authentication",error.kind) }
        assertEquals(2,fake.routes.size)
        fake.list = fake.vectors.getJSONObject("vehicles").getJSONObject("input")
        try { client.state("LVVTEST0000000002"); fail() } catch (error: CheryException) { assertEquals("protocol",error.kind) }
        fake.routeOverride = "/other/route"
        try { client.vehicles(); fail() } catch (error: CheryException) { assertEquals("protocol",error.kind) }
        fake.routeOverride = null; fake.code = "503"
        try { client.vehicles(); fail() } catch (error: STSPException) { assertEquals("503",error.code) }
    }
    @Test fun duplicateWithinOneGroupIsRejectedAndPayloadAccountMismatchFails() {
        val fake = Fake(); val row = fake.list.getJSONArray("bindDtos").getJSONObject(0)
        val duplicate = JSONObject().put("bindDtos",JSONArray().put(row).put(row)).put("grantDtos",JSONArray())
        try { JetourSTSPClient.mergeVehicles(duplicate); fail() } catch (error: CheryException) { assertEquals("protocol",error.kind) }
        fake.list.put("userId","another-user")
        val client = JetourSTSPClient(fake.config,"fixture-token","stable-device",fake)
        try { client.vehicles(); fail() } catch (error: CheryException) { assertEquals("protocol",error.kind) }
        assertFalse(fake.routes.any { it.endsWith("queryVehStatusEV") })
    }
    @Test fun strictRsaRejectsEmptyTruncatedAndNoncanonicalBlocks() {
        val row = fixture("stsp_vectors")
        val key = KeyFactory.getInstance("RSA").generatePublic(X509EncodedKeySpec(Base64.getDecoder().decode(row.getString("public_key_base64")))) as RSAPublicKey
        assertEquals("synthetic-auth-user",JSONObject(String(JetourSTSPClient.recover(Base64.getDecoder().decode(row.getString("auth")),key),Charsets.UTF_8)).getString("userId"))
        for (bad in listOf(ByteArray(0),byteArrayOf(0),ByteArray(256) { 0xff.toByte() },ByteArray(256))) {
            try { JetourSTSPClient.recover(bad,key); fail() } catch (error: CheryException) { assertEquals("protocol",error.kind) }
        }
    }
    @Test fun normalizedUserIdRejectsBooleanFractionOverflowAndControls() {
        assertEquals("42",JetourSTSPClient.normalizeUserID(42))
        for (invalid in listOf(true,JSONObject.NULL,-1,1.5,9_007_199_254_740_992L,"user\n")) {
            try { JetourSTSPClient.normalizeUserID(invalid); fail() } catch (error: CheryException) { assertEquals("protocol",error.kind) }
        }
    }
}
