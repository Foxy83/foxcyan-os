#include "foxcyan_editor.h"

#include "panneau.gen.h"

#include "core/io/dir_access.h"
#include "core/io/file_access.h"
#include "core/io/zip_io.h"
#include "core/object/callable_mp.h"
#include "core/object/class_db.h"
#include "core/version.h"
#include "editor/export/editor_export.h"
#include "editor/export/editor_export_platform.h"
#include "editor/export/editor_export_preset.h"
#include "editor/file_system/editor_paths.h"
#include "editor/themes/editor_scale.h"
#include "modules/gdscript/gdscript.h"
#include "scene/gui/button.h"
#include "scene/main/window.h"
#include "servers/display/display_server.h"

String FoxcyanEditor::version_modeles() const {
	return GODOT_VERSION_FULL_CONFIG;
}

String FoxcyanEditor::dossier_modeles() const {
	return EditorPaths::get_singleton()->get_export_templates_dir().path_join(GODOT_VERSION_FULL_CONFIG);
}

String FoxcyanEditor::dossier_config() const {
	return EditorPaths::get_singleton()->get_config_dir();
}

String FoxcyanEditor::dossier_cache() const {
	return EditorPaths::get_singleton()->get_temp_dir();
}

float FoxcyanEditor::echelle() const {
	return EDSCALE;
}

Dictionary FoxcyanEditor::exporte(const String &p_plateforme, const String &p_chemin, const Dictionary &p_options) {
	Dictionary r;
	r["ok"] = false;
	EditorExport *ex = EditorExport::get_singleton();
	Ref<EditorExportPlatform> pf;
	for (int i = 0; ex && i < ex->get_export_platform_count(); i++) {
		if (ex->get_export_platform(i)->get_os_name() == p_plateforme) {
			pf = ex->get_export_platform(i);
		}
	}
	if (pf.is_null()) {
		r["message"] = String::utf8("Cette version n’est pas disponible ici.");
		return r;
	}
	// Réglages d'export faits pour l'occasion : ceux du projet ne sont ni lus ni changés.
	Ref<EditorExportPreset> pr = pf->create_preset();
	pr->set_name("PowerUp");
	pr->set_export_filter(EditorExportPreset::EXPORT_ALL_RESOURCES);
	pr->update_value_overrides();
	for (const KeyValue<Variant, Variant> &kv : p_options) {
		pr->set(kv.key, kv.value);
	}
	pf->clear_messages();
	String raison;
	bool manque = false;
	if (!pf->can_export(pr, raison, manque, false)) {
		r["message"] = raison.strip_edges();
		r["modeles"] = manque;
		return r;
	}
	Error err = pf->export_project(pr, false, p_chemin);
	PackedStringArray erreurs;
	for (int i = 0; i < pf->get_message_count(); i++) {
		EditorExportPlatform::ExportMessage m = pf->get_message(i);
		if (m.msg_type == EditorExportPlatform::EXPORT_MESSAGE_ERROR) {
			erreurs.push_back(m.text);
		}
	}
	r["ok"] = err == OK && erreurs.is_empty();
	r["message"] = String("\n").join(erreurs);
	return r;
}

Error FoxcyanEditor::zippe(const String &p_archive, const Dictionary &p_fichiers, const PackedStringArray &p_executables) {
	Ref<FileAccess> io;
	zlib_filefunc_def api = zipio_create_io(&io);
	zipFile z = zipOpen2(p_archive.utf8().get_data(), APPEND_STATUS_CREATE, nullptr, &api);
	ERR_FAIL_NULL_V(z, ERR_CANT_CREATE);
	Vector<uint8_t> bloc;
	bloc.resize(1 << 20);
	Error err = OK;
	for (const KeyValue<Variant, Variant> &kv : p_fichiers) {
		const String nom = kv.key;
		Ref<FileAccess> f = FileAccess::open(kv.value, FileAccess::READ);
		if (f.is_null()) {
			err = ERR_CANT_OPEN;
			break;
		}
		zip_fileinfo zi = {};
		zi.tmz_date.tm_year = 2026;
		zi.tmz_date.tm_mday = 1;
		zi.external_fa = (p_executables.has(nom) ? 0100755UL : 0100644UL) << 16;
		const String ext = nom.get_extension().to_lower();
		const bool deja = ext == "png" || ext == "jpg" || ext == "jpeg" || ext == "webp" || ext == "ogg" || ext == "mp3" || ext == "zip";
		// Créateur « Unix » pour garder le droit de lancer le jeu ; bit 11 : noms en UTF-8.
		if (zipOpenNewFileInZip4(z, nom.utf8().get_data(), &zi, nullptr, 0, nullptr, 0, nullptr, deja ? 0 : Z_DEFLATED, Z_DEFAULT_COMPRESSION, 0, -MAX_WBITS, DEF_MEM_LEVEL, Z_DEFAULT_STRATEGY, nullptr, 0, 0x0314, 1 << 11) != ZIP_OK) {
			err = ERR_FILE_CANT_WRITE;
			break;
		}
		while (err == OK) {
			const uint64_t n = f->get_buffer(bloc.ptrw(), bloc.size());
			if (n == 0) {
				break;
			}
			if (zipWriteInFileInZip(z, bloc.ptr(), n) != ZIP_OK) {
				err = ERR_FILE_CANT_WRITE;
			}
		}
		zipCloseFileInZip(z);
		if (err != OK) {
			break;
		}
	}
	if (zipClose(z, nullptr) != ZIP_OK && err == OK) {
		err = ERR_FILE_CANT_WRITE;
	}
	return err;
}

Error FoxcyanEditor::dezippe(const String &p_archive, const String &p_dossier) {
	Ref<FileAccess> io;
	zlib_filefunc_def api = zipio_create_io(&io);
	unzFile z = unzOpen2(p_archive.utf8().get_data(), &api);
	ERR_FAIL_NULL_V(z, ERR_FILE_CORRUPT);
	Ref<DirAccess> da = DirAccess::create(DirAccess::ACCESS_FILESYSTEM);
	Vector<uint8_t> bloc;
	bloc.resize(1 << 20);
	Error err = OK;
	for (int r = unzGoToFirstFile(z); r == UNZ_OK && err == OK; r = unzGoToNextFile(z)) {
		unz_file_info info;
		char brut[4096];
		if (unzGetCurrentFileInfo(z, &info, brut, sizeof(brut) - 1, nullptr, 0, nullptr, 0) != UNZ_OK) {
			err = ERR_FILE_CORRUPT;
			break;
		}
		brut[sizeof(brut) - 1] = 0;
		const String nom = String::utf8(brut).replace_char('\\', '/');
		// Rien ne doit sortir du dossier choisi.
		if (nom.is_empty() || nom.begins_with("/") || nom.contains_char(':') || ("/" + nom + "/").contains("/../")) {
			continue;
		}
		const String dest = p_dossier.path_join(nom);
		if (nom.ends_with("/")) {
			da->make_dir_recursive(dest);
			continue;
		}
		da->make_dir_recursive(dest.get_base_dir());
		Ref<FileAccess> f = FileAccess::open(dest, FileAccess::WRITE);
		if (f.is_null() || unzOpenCurrentFile(z) != UNZ_OK) {
			err = ERR_FILE_CANT_WRITE;
			break;
		}
		int n = 0;
		while ((n = unzReadCurrentFile(z, bloc.ptrw(), bloc.size())) > 0) {
			f->store_buffer(bloc.ptr(), n);
		}
		if (unzCloseCurrentFile(z) != UNZ_OK || n < 0) {
			err = ERR_FILE_CORRUPT;
		}
	}
	unzClose(z);
	return err;
}

Window *FoxcyanEditor::cree_panneau(bool p_gestionnaire) {
	Ref<GDScript> gd;
	gd.instantiate();
	gd->set_path("res://addons/.foxcyan/panneau.gd");
	gd->set_source_code(String::utf8((const char *)foxcyan_panneau));
	ERR_FAIL_COND_V(gd->reload() != OK, nullptr);
	Ref<FoxcyanEditor> ed;
	ed.instantiate();
	Window *w = memnew(Window);
	w->set_visible(false);
	w->set_script(gd);
	w->set("ed", ed);
	w->set("gestionnaire", p_gestionnaire);
	return w;
}

void FoxcyanEditor::_bind_methods() {
	ClassDB::bind_method(D_METHOD("version_modeles"), &FoxcyanEditor::version_modeles);
	ClassDB::bind_method(D_METHOD("dossier_modeles"), &FoxcyanEditor::dossier_modeles);
	ClassDB::bind_method(D_METHOD("dossier_config"), &FoxcyanEditor::dossier_config);
	ClassDB::bind_method(D_METHOD("dossier_cache"), &FoxcyanEditor::dossier_cache);
	ClassDB::bind_method(D_METHOD("echelle"), &FoxcyanEditor::echelle);
	ClassDB::bind_method(D_METHOD("exporte", "plateforme", "chemin", "options"), &FoxcyanEditor::exporte);
	ClassDB::bind_method(D_METHOD("zippe", "archive", "fichiers", "executables"), &FoxcyanEditor::zippe);
	ClassDB::bind_method(D_METHOD("dezippe", "archive", "dossier"), &FoxcyanEditor::dezippe);
}

void FoxcyanEditorPlugin::_cree() {
	if (panneau) {
		return;
	}
	panneau = FoxcyanEditor::cree_panneau(false);
	ERR_FAIL_NULL(panneau);
	panneau->set("bouton", bouton);
	add_child(panneau);
	panneau->call("demarre"); // sauvegarde en temps réel, et choix faits dans « Nouveau projet »
}

void FoxcyanEditorPlugin::_ouvre() {
	_cree();
	ERR_FAIL_NULL(panneau);
	panneau->call("ouvre");
}

void FoxcyanEditorPlugin::_notification(int p_what) {
	if (p_what == NOTIFICATION_READY && DisplayServer::get_singleton()->get_name() != "headless") {
		callable_mp(this, &FoxcyanEditorPlugin::_cree).call_deferred();
	}
}

FoxcyanEditorPlugin::FoxcyanEditorPlugin() {
	Button *b = memnew(Button);
	bouton = b;
	b->set_text("Foxcyan");
	b->set_theme_type_variation("FlatButton");
	b->set_tooltip_text(String::utf8("Ranger ce projet dans MyCloud ou publier ton jeu sur PowerUp"));
	b->connect(SceneStringName(pressed), callable_mp(this, &FoxcyanEditorPlugin::_ouvre));
	add_control_to_container(CONTAINER_TOOLBAR, b);
}
