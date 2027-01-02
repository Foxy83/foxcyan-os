package fr.foxcyan.mysurf

import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test

class Verifie {
    @Test fun coffre() { // valeurs calculées par le code du site
        val (kek, auth) = Chiffre.derive("Re\u0301nard é 42!", Chiffre.un("c2VsLWRlLXNlaXplLW9jdA=="), 5000); assertEquals("7YcH020yNPLb0c9IrsfFPqWYVPu1CnAB8MtFZf9KYNg=", auth); assertEquals("clé du coffre", String(Chiffre.ouvre(kek, "BwcHBwcHBwcHBwcHJ3GZ3Ldy3M3aW8Z3QatIgjm+R3adulaYUfeC8LeT", "fxv-key")))
        assertEquals("aller retour", String(Chiffre.ouvre(kek, Chiffre.chiffre(kek, "aller retour".toByteArray(), "fxv-item"), "fxv-item")))
    }
    private fun o(s: String) = JSONObject(s)
    private fun sain(s: JSONObject) { val t = s.getJSONObject("t"); val c = s.getJSONObject("c"); val vus = HashSet<String>(); for (p in c.keys()) { val l = c.getJSONArray(p); for (k in 0 until l.length()) { val i = l.getString(k); assertTrue("double $i", vus.add(i)); assertEquals(p, t.getJSONArray(i).getString(1)) } }; assertEquals(t.keys().asSequence().toSet(), vus) }
    @Test fun favoris() {
        val s = o("""{"t":{"A":[0,"toolbar_____","Dossier",""],"B":[1,"A","Un","https://un.fr/"],"C":[1,"toolbar_____","Deux","https://deux.fr/"],"S":[2,"toolbar_____","",""]},"c":{"toolbar_____":["A","S","C"],"A":["B"],"menu________":[],"unfiled_____":[],"mobile______":[]}}""")
        fun j(x: String) { Favoris.joue(s, o(x)); sain(s) }
        j("""{"a":"+","i":"D","p":"mobile______","n":"Trois","u":"https://trois.fr/"}"""); assertEquals(5, s.getJSONObject("t").length())
        j("""{"a":"+","i":"E","p":"mobile______","n":"Encore","u":"https://trois.fr/"}"""); assertEquals(5, s.getJSONObject("t").length()) // pas de double
        j("""{"a":"+","i":"F","p":"parti","n":"Quatre","u":"https://quatre.fr/"}"""); assertEquals("mobile______", s.getJSONObject("t").getJSONArray("F").getString(1)) // dossier supprimé ailleurs
        j("""{"a":"=","i":"C","n":"Deux bis","u":"https://deux.fr/x","p":"A"}"""); assertEquals("[\"B\",\"C\"]", s.getJSONObject("c").getJSONArray("A").toString()); assertEquals("https://deux.fr/x", s.getJSONObject("t").getJSONArray("C").getString(3))
        j("""{"a":"=","i":"B","n":"Un","u":"","p":""}"""); assertEquals("https://un.fr/", s.getJSONObject("t").getJSONArray("B").getString(3))
        j("""{"a":"-","i":"zzz"}"""); j("""{"a":"-","i":"A"}"""); assertEquals(setOf("S", "D", "F"), s.getJSONObject("t").keys().asSequence().toSet()); assertEquals("[\"S\"]", s.getJSONObject("c").getJSONArray("toolbar_____").toString())
    }
    @Test fun adresse() {
        fun m(u: String) = Adresse.morceaux(u)?.joinToString("|") { it.first + "=" + when (it.second) { Theme.CYAN -> "c"; Theme.ROUGE -> "r"; Theme.BLANC -> "b"; else -> "g" } }
        assertEquals("https=c|://=g|ftp.=b|foxcyan.fr=c|/index.php=g", m("https://ftp.foxcyan.fr/index.php")); assertEquals("http=r|://=g|a.b.=b|ex.co.uk=c|:8080/x=g", m("http://a.b.ex.co.uk:8080/x")); assertEquals("https=c|://=g|foxcyan.fr=c", m("https://foxcyan.fr/"))
        assertEquals("http=r|://=g|192.168.1.1=c", m("http://192.168.1.1/")); assertEquals("https=c|://=g|ex.fr=c|/a=g", m("https://moi:mdp@ex.fr/a")); assertNull(m("about:blank"))
        assertEquals("https=c|://=g|foxcyan.fr.connexion-securisee.=b|pirate.com=c", m("https://foxcyan.fr.connexion-securisee.pirate.com/login")); assertTrue(Adresse.longue("https://foxcyan.fr.connexion-securisee.pirate.com/login")); assertFalse(Adresse.longue("https://ftp.foxcyan.fr/index.php"))
    }
}
