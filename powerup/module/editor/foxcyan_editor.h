#pragma once

#include "core/object/ref_counted.h"
#include "editor/plugins/editor_plugin.h"

class Button;
class Window;

/** Ce que le panneau Foxcyan ne peut pas faire seul : exporter le projet, fabriquer et ouvrir des archives. */
class FoxcyanEditor : public RefCounted {
	GDCLASS(FoxcyanEditor, RefCounted);

protected:
	static void _bind_methods();

public:
	String version_modeles() const;
	String dossier_modeles() const;
	String dossier_config() const;
	String dossier_cache() const;
	float echelle() const;
	Dictionary exporte(const String &p_plateforme, const String &p_chemin, const Dictionary &p_options);
	Error zippe(const String &p_archive, const Dictionary &p_fichiers, const PackedStringArray &p_executables);
	Error dezippe(const String &p_archive, const String &p_dossier);

	static Window *cree_panneau(bool p_gestionnaire);
};

class FoxcyanEditorPlugin : public EditorPlugin {
	GDCLASS(FoxcyanEditorPlugin, EditorPlugin);

	Window *panneau = nullptr;
	Button *bouton = nullptr;
	void _cree();
	void _ouvre();

protected:
	void _notification(int p_what);

public:
	virtual String get_plugin_name() const override { return "Foxcyan"; }
	FoxcyanEditorPlugin();
};
