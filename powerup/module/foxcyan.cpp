#include "foxcyan.h"

#include "core/io/json.h"

#ifdef WEB_ENABLED
#include "core/config/engine.h"

static Variant _js(const String &p_code) {
	Object *js = Engine::get_singleton()->has_singleton("JavaScriptBridge") ? Engine::get_singleton()->get_singleton_object("JavaScriptBridge") : nullptr;
	return js ? js->call("eval", p_code, true) : Variant();
}
#else
#include "core/io/file_access.h"
#include "core/os/os.h"

// Jeu installé et lancé par Arcade : il écrit ses scores et ses succès dans le fichier qu'Arcade lui donne.
static void _arcade(const Dictionary &p_d) {
	const String chemin = OS::get_singleton()->get_environment("FOXCYAN_ARCADE");
	if (chemin.is_empty()) {
		return;
	}
	Ref<FileAccess> f = FileAccess::open(chemin, FileAccess::exists(chemin) ? FileAccess::READ_WRITE : FileAccess::WRITE);
	if (f.is_valid()) {
		f->seek_end();
		f->store_line(JSON::stringify(p_d));
	}
}
#endif

Foxcyan *Foxcyan::singleton = nullptr;

bool Foxcyan::is_on_powerup() const {
#ifdef WEB_ENABLED
	return _js("window.parent !== window");
#else
	return !OS::get_singleton()->get_environment("FOXCYAN_ARCADE").is_empty();
#endif
}

void Foxcyan::submit_score(int64_t p_score) {
#ifdef WEB_ENABLED
	_js(vformat("window.parent !== window && window.parent.postMessage({pu:'score',score:%d},'*')", p_score));
#else
	Dictionary d;
	d["pu"] = "score";
	d["score"] = p_score;
	_arcade(d);
#endif
}

void Foxcyan::unlock_trophy(const String &p_id, const String &p_title) {
	Dictionary d;
	d["pu"] = "trophee";
	d["code"] = p_id;
	d["titre"] = p_title;
#ifdef WEB_ENABLED
	_js("window.parent !== window && window.parent.postMessage(" + JSON::stringify(d) + ",'*')");
#else
	_arcade(d);
#endif
}

void Foxcyan::_bind_methods() {
	ClassDB::bind_method(D_METHOD("is_on_powerup"), &Foxcyan::is_on_powerup);
	ClassDB::bind_method(D_METHOD("submit_score", "score"), &Foxcyan::submit_score);
	ClassDB::bind_method(D_METHOD("unlock_trophy", "id", "title"), &Foxcyan::unlock_trophy);
}
