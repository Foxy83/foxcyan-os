package fr.foxcyan.mysurf

import java.security.SecureRandom
import java.text.Normalizer
import java.util.Base64
import javax.crypto.Cipher
import javax.crypto.Mac
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec

/** Le chiffrement de MyVault, identique à celui du site et de MySurf sur ordinateur. */
object Chiffre {
    fun b64(b: ByteArray): String = Base64.getEncoder().encodeToString(b)
    fun un(s: String): ByteArray = Base64.getMimeDecoder().decode(s)
    private fun gcm(mode: Int, k: ByteArray, iv: ByteArray, a: String) = Cipher.getInstance("AES/GCM/NoPadding").apply { init(mode, SecretKeySpec(k, "AES"), GCMParameterSpec(128, iv)); updateAAD(a.toByteArray()) }
    fun chiffre(k: ByteArray, o: ByteArray, a: String): String { val iv = ByteArray(12).also { SecureRandom().nextBytes(it) }; return b64(iv + gcm(Cipher.ENCRYPT_MODE, k, iv, a).doFinal(o)) }
    fun ouvre(k: ByteArray, s: String, a: String): ByteArray { val r = un(s); return gcm(Cipher.DECRYPT_MODE, k, r.copyOf(12), a).doFinal(r, 12, r.size - 12) }
    private fun hmac(k: ByteArray, vararg m: ByteArray) = Mac.getInstance("HmacSHA256").run { init(SecretKeySpec(k, "HmacSHA256")); m.forEach { update(it) }; doFinal() }
    /** Mêmes calculs que MyVault : PBKDF2-SHA256 puis HKDF. */
    fun derive(mdp: String, sel: ByteArray, tours: Int): Pair<ByteArray, String> {
        val p = Normalizer.normalize(mdp, Normalizer.Form.NFC).toByteArray(); val mac = Mac.getInstance("HmacSHA256").apply { init(SecretKeySpec(p, "HmacSHA256")) }
        mac.update(sel); var u = mac.doFinal(byteArrayOf(0, 0, 0, 1)); val b = u.clone(); val x = ByteArray(32); for (i in 1 until tours) { mac.update(u); mac.doFinal(x, 0); u = x; for (k in 0 until 32) b[k] = (b[k].toInt() xor x[k].toInt()).toByte() }
        val prk = hmac("foxcyan-vault-v1".toByteArray(), b); fun h(i: String) = hmac(prk, i.toByteArray(), byteArrayOf(1))
        return h("kek") to b64(h("auth"))
    }
}
