#include "register_types.h"

#include "foxcyan.h"

#include "core/config/engine.h"
#include "core/object/class_db.h"

#ifdef TOOLS_ENABLED
#include "editor/foxcyan_editor.h"
#endif

static Foxcyan *foxcyan = nullptr;

void initialize_foxcyan_module(ModuleInitializationLevel p_level) {
	if (p_level == MODULE_INITIALIZATION_LEVEL_SCENE) {
		GDREGISTER_ABSTRACT_CLASS(Foxcyan);
		foxcyan = memnew(Foxcyan);
		Engine::get_singleton()->add_singleton(Engine::Singleton("Foxcyan", Foxcyan::get_singleton()));
	}
#ifdef TOOLS_ENABLED
	if (p_level == MODULE_INITIALIZATION_LEVEL_EDITOR) {
		GDREGISTER_INTERNAL_CLASS(FoxcyanEditor);
		EditorPlugins::add_by_type<FoxcyanEditorPlugin>();
	}
#endif
}

void uninitialize_foxcyan_module(ModuleInitializationLevel p_level) {
	if (p_level == MODULE_INITIALIZATION_LEVEL_SCENE && foxcyan) {
		Engine::get_singleton()->remove_singleton("Foxcyan");
		memdelete(foxcyan);
		foxcyan = nullptr;
	}
}
