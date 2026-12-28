#!/usr/bin/env python3
"""marque.py <source> : habille le moteur en PowerEngine. La licence, les auteurs et les crédits d'origine restent en place."""
import re, shutil, sys, glob, os
from pathlib import Path
S = Path(sys.argv[1]); I = Path(__file__).parent / 'images'
def ed(f, *l):
    p = S / f; s = p.read_text('utf8')
    for a, b in l:
        assert a in s, (f, a[:80]); s = s.replace(a, b)
    p.write_text(s, 'utf8')
ed('version.py', ('short_name = "godot"', 'short_name = "powerup"'), ('name = "Godot Engine"', 'name = "PowerEngine"'), ('"https://godotengine.org"', '"https://engine.foxcyan.fr"'))
# ---- textes visibles, traductions comprises. Restent tels quels : crédits, licence, noms techniques et versions 2, 3 et 4 du moteur.
GARDE = re.compile(r'Godot Engine contributors|Thanks from the Godot community|Godot Engine relies|Thank you for choosing|Godot Physics|Godot [0-9]|Godot Shad|godotengine|project\.godot|Godot %s\.%s|C#')
neuf = lambda t: t.replace('Godot Engine', 'PowerEngine').replace('Godot', 'PowerEngine')
n = 0
for f in [*S.glob('editor/**/*.cpp'), *S.glob('main/*.cpp'), *S.glob('modules/**/*.cpp'), *S.glob('platform/**/*.cpp')]:
    s = f.read_text('utf8'); o = []
    for l in s.split('\n'):
        if 'TTR' in l and 'Godot' in l: l = re.sub(r'(TTRC?N?\(")((?:[^"\\]|\\.)*)(")', lambda m: m[1] + (m[2] if GARDE.search(m[2]) else neuf(m[2])) + m[3], l)
        o.append(l)
    t = '\n'.join(o)
    if t != s: f.write_text(t, 'utf8'); n += 1
print('fichiers', n)
n = 0
for f in S.glob('editor/translations/editor/*.po*'):
    s = f.read_text('utf8'); b = s.split('\n\n')
    for i, x in enumerate(b):
        k = x.find('msgid ')
        if 'Godot' in x and k >= 0 and i:
            d = re.sub(r'"\n"', '', x[k:x.find('msgstr')])
            if 'Godot' in d and not GARDE.search(d): b[i] = x[:k] + neuf(x[k:]); n += 1
    f.write_text('\n\n'.join(b), 'utf8')
print('traductions', n)
# ---- menus : la communauté PowerUp à la place des dons
ed('editor/editor_node.cpp', ('TTRC("Support PowerEngine Development")', 'TTRC("PowerUp Community")'))
s = (S / 'editor/editor_node.cpp').read_text('utf8'); s = re.sub(r'https://(?:fund\.)?godotengine\.org/(?:donate[^"]*|\?[^"]*)', 'https://powerup.foxcyan.fr/', s); s = s.replace('SNAME("Heart")', 'SNAME("Godot")'); (S / 'editor/editor_node.cpp').write_text(s, 'utf8')
s = (S / 'editor/project_manager/project_manager.cpp').read_text('utf8'); s = s.replace('donate_btn->set_text(TTRC("Donate"))', 'donate_btn->set_text("PowerUp")').replace('get_editor_theme_icon("Heart")', 'get_editor_theme_icon("Godot")'); s = re.sub(r'https://(?:fund\.)?godotengine\.org/(?:donate[^"]*|\?[^"]*)', 'https://powerup.foxcyan.fr/', s); (S / 'editor/project_manager/project_manager.cpp').write_text(s, 'utf8')
# ---- à propos : d'où vient le moteur, en clair
ed('editor/gui/editor_about.cpp', ('String(U"© 2014-present ")', 'String(U"PowerEngine © 2026 Foxcyan. Basé sur Godot Engine, sous licence MIT.\\n© 2014-present ")'))
# ---- couleurs
ed('editor/themes/editor_theme_manager.cpp', ('preset_accent_color = Color(0.337, 0.62, 1.0);\n\t\t\t\tpreset_base_color = Color(0.161, 0.161, 0.161);', 'preset_accent_color = Color(0.0, 0.898, 1.0);\n\t\t\t\tpreset_base_color = Color(0.031, 0.098, 0.125);'))
ed('editor/settings/editor_settings.cpp', ('"interface/theme/base_color", Color(0.14, 0.14, 0.14)', '"interface/theme/base_color", Color(0.031, 0.098, 0.125)'), ('"interface/theme/accent_color", Color(0.34, 0.62, 1.0)', '"interface/theme/accent_color", Color(0.0, 0.898, 1.0)'))
ed('main/main_builders.py', ('Color(0.14, 0.14, 0.14)', 'Color(0.008, 0.035, 0.047)'), ('Color(0.125, 0.145, 0.192)', 'Color(0.008, 0.035, 0.047)'))
# ---- images
for a, b in [('Logo', 'Logo'), ('TitleBarLogo', 'TitleBarLogo'), ('DefaultProjectIcon', 'DefaultProjectIcon'), ('Godot', 'Godot'), ('GodotFile', 'GodotFile'), ('GodotMonochrome', 'GodotMonochrome')]: shutil.copy(I / (a + '.svg'), S / f'editor/icons/{b}.svg')
for f in ['splash.png', 'app_icon.png']: shutil.copy(I / f, S / 'main' / f)
shutil.copy(I / 'splash.png', S / 'main/splash_editor.png'); shutil.copy(I / 'logo-web.svg', S / 'misc/dist/html/logo.svg')
for f in ['godot.ico', 'godot_console.ico']: shutil.copy(I / 'powerengine.ico', S / 'platform/windows' / f)
for f in ['godot_res.rc', 'godot_res_wrap.rc']:
    p = S / 'platform/windows' / f; s = p.read_text('utf8'); s = s.replace('VALUE "CompanyName",            "Godot Engine"', 'VALUE "CompanyName",            "Foxcyan"').replace('"https://godotengine.org"', '"https://engine.foxcyan.fr"').replace('"(c) 2007-present Juan', '"(c) 2026 Foxcyan. (c) 2007-present Juan'); p.write_text(s, 'utf8')
# ---- éditeur dans le navigateur
p = S / 'misc/dist/html/editor.html'; s = p.read_text('utf8')
for a, b in [('Godot Engine Web Editor', 'PowerEngine'), ('Use the Godot Engine editor directly in your web browser, without having to install anything.', 'Crée tes jeux 2D et 3D dans ton navigateur, sans rien installer.'), ('Godot Engine logo', 'PowerEngine'), ('Start Godot Editor', 'Ouvrir PowerEngine'), ('Godot Web Editor', 'PowerEngine'), ('native Godot Editor', 'version à installer'), ('content="Godot Engine"', 'content="Foxcyan"'), ('content="Godot"', 'content="PowerEngine"'), ('height="414"', 'height="256"')]: s = s.replace(a, b)
s = s.replace('#478cbf', '#00e5ff').replace('#202531', '#02090c'); p.write_text(s, 'utf8')
m = S / 'misc/dist/html/manifest.json'; m.write_text(re.sub(r'Godot(?: Engine)?(?: Web)?(?: Editor)?', 'PowerEngine', m.read_text('utf8')), 'utf8')
# ---- Linux
for f in S.glob('misc/dist/linux/*'):
    if f.suffix in ('.desktop', '.xml'): f.write_text(neuf(f.read_text('utf8')), 'utf8')
print('habillé')
# ---- partie Foxcyan : panneau de l'éditeur, scores et succès, sauvegardes gardées par PowerUp
if (Path(__file__).parent / 'module').is_dir():
    shutil.rmtree(S / 'modules/foxcyan', ignore_errors=True); shutil.copytree(Path(__file__).parent / 'module', S / 'modules/foxcyan')
    ed('editor/project_manager/project_manager.cpp',
       ('#include "editor/asset_library', '#include "modules/foxcyan/editor/foxcyan_editor.h"\n#include "editor/asset_library'),
       ('\t\tquick_settings_button = memnew(Button);', '\t\tButton *foxcyan_btn = memnew(Button);\n\t\tfoxcyan_btn->set_flat(true);\n\t\tfoxcyan_btn->set_text("MyCloud");\n\t\tfoxcyan_btn->connect(SceneStringName(pressed), callable_mp(this, &ProjectManager::_foxcyan));\n\t\tright_hbox->add_child(foxcyan_btn);\n\n\t\tquick_settings_button = memnew(Button);'),
       ('void ProjectManager::_show_quick_settings() {', 'void ProjectManager::_foxcyan() {\n\tif (!foxcyan_panneau) {\n\t\tfoxcyan_panneau = FoxcyanEditor::cree_panneau(true);\n\t\tERR_FAIL_NULL(foxcyan_panneau);\n\t\tadd_child(foxcyan_panneau);\n\t}\n\tfoxcyan_panneau->call("ouvre");\n}\n\nvoid ProjectManager::_show_quick_settings() {'))
    ed('editor/project_manager/project_manager.h', ('\tvoid _show_quick_settings();', '\tvoid _show_quick_settings();\n\tWindow *foxcyan_panneau = nullptr;\n\tvoid _foxcyan();'))
    # ---- fenêtre « Nouveau projet » : MyCloud et MyGit à la place des métadonnées Git
    ed('editor/project_manager/project_dialog.h', ('\tOptionButton *vcs_metadata_selection = nullptr;', '\tOptionButton *vcs_metadata_selection = nullptr;\n\tCheckBox *fox_direct = nullptr;\n\tCheckBox *fox_git = nullptr;\n\tCheckBox *fox_public = nullptr;\n\tLineEdit *fox_depot = nullptr;\n\tbool fox_depot_main = false;\n\tvoid _fox_nom();\n\tvoid _fox_note(const String &p_path);'))
    ed('editor/project_manager/project_dialog.cpp',
       ('\tdefault_files_container = memnew(HBoxContainer);\n\tvb->add_child(default_files_container);\n', '\tdefault_files_container = memnew(VBoxContainer);\n\tdefault_files_container->set_auto_translate_mode(AUTO_TRANSLATE_MODE_DISABLED);\n\tvb->add_child(default_files_container);\n'),
       ('\tl->set_text(TTRC("Version Control Metadata:"));\n\tdefault_files_container->add_child(l);\n', '\tl->set_text("Foxcyan");\n\tl->set_theme_type_variation("HeaderSmall");\n\tdefault_files_container->add_child(l);\n\tfox_direct = memnew(CheckBox);\n\tfox_direct->set_text(String::utf8("Sauvegarder en temps réel dans MyCloud"));\n\tdefault_files_container->add_child(fox_direct);\n\tHBoxContainer *fox_ligne = memnew(HBoxContainer);\n\tdefault_files_container->add_child(fox_ligne);\n\tfox_git = memnew(CheckBox);\n\tfox_git->set_text(String::utf8("Créer un dépôt MyGit"));\n\tfox_ligne->add_child(fox_git);\n\tfox_depot = memnew(LineEdit);\n\tfox_depot->set_h_size_flags(Control::SIZE_EXPAND_FILL);\n\tfox_depot->set_placeholder(String::utf8("Nom du dépôt"));\n\tfox_depot->set_accessibility_name(String::utf8("Nom du dépôt"));\n\tfox_ligne->add_child(fox_depot);\n\tfox_public = memnew(CheckBox);\n\tfox_public->set_text("Public");\n\tfox_public->set_tooltip_text(String::utf8("Tout le monde peut voir le code. Sinon, toi seulement."));\n\tfox_ligne->add_child(fox_public);\n\tfox_depot->hide();\n\tfox_public->hide();\n\tfox_git->connect(SceneStringName(toggled), callable_mp((CanvasItem *)fox_depot, &CanvasItem::set_visible));\n\tfox_git->connect(SceneStringName(toggled), callable_mp((CanvasItem *)fox_public, &CanvasItem::set_visible));\n\tfox_depot->connect(SceneStringName(text_changed), callable_mp(this, &ProjectDialog::_project_name_changed).unbind(1));\n'),
       ('\tdefault_files_container->add_child(vcs_metadata_selection);\n', '\tvcs_metadata_selection->hide();\n\tdefault_files_container->add_child(vcs_metadata_selection);\n'),
       ('void ProjectDialog::_project_name_changed() {\n', 'void ProjectDialog::_fox_nom() {\n\t// Le nom du dépôt suit celui du projet, tant qu\'on ne l\'a pas changé à la main.\n\tif (fox_depot->has_focus()) {\n\t\tfox_depot_main = !fox_depot->get_text().is_empty();\n\t}\n\tif (fox_depot_main) {\n\t\treturn;\n\t}\n\tconst String avec = String::utf8("àâäáãéèêëíìîïóòôöõúùûüçñÀÂÄÁÉÈÊËÎÏÔÖÙÛÜÇ");\n\tconst String sans = "aaaaaeeeeiiiiooooouuuucnAAAAEEEEIIOOUUUC";\n\tconst String n = project_name->get_text().strip_edges();\n\tString r;\n\tfor (int i = 0; i < n.length(); i++) {\n\t\tchar32_t c = n[i];\n\t\tconst int k = avec.find_char(c);\n\t\tif (k >= 0) {\n\t\t\tc = sans[k];\n\t\t}\n\t\tconst bool ok = is_ascii_alphanumeric_char(c) || c == \'.\' || c == \'_\' || c == \'-\';\n\t\tif (ok || (!r.is_empty() && !r.ends_with("-"))) {\n\t\t\tr += ok ? c : U\'-\';\n\t\t}\n\t}\n\tfox_depot->set_text(r.lstrip("-.").rstrip("-.").left(60));\n}\n\nvoid ProjectDialog::_fox_note(const String &p_path) {\n\t// Lu puis effacé par le panneau Foxcyan, à l\'ouverture du projet.\n\tif (!fox_direct->is_pressed() && !fox_git->is_pressed()) {\n\t\treturn;\n\t}\n\tRef<DirAccess> d = DirAccess::create(DirAccess::ACCESS_FILESYSTEM);\n\td->make_dir_recursive(p_path.path_join(".foxcyan"));\n\tRef<ConfigFile> c;\n\tc.instantiate();\n\tc->set_value("projet", "direct", fox_direct->is_pressed());\n\tif (fox_git->is_pressed()) {\n\t\tc->set_value("projet", "git", fox_depot->get_text().strip_edges());\n\t\tc->set_value("projet", "git_public", fox_public->is_pressed());\n\t}\n\tc->save(p_path.path_join(".foxcyan").path_join("nouveau.cfg"));\n}\n\nvoid ProjectDialog::_project_name_changed() {\n\t_fox_nom();\n'),
       ('\t\tEditorVCSInterface::create_vcs_metadata_files(', '\t\t_fox_note(path);\n\t\tEditorVCSInterface::create_vcs_metadata_files('),
       ('#include "project_dialog.h"\n', '#include "project_dialog.h"\n\n#include "core/io/config_file.h"\n'))
    h = S / 'editor/project_manager/project_dialog.h'; t = h.read_text('utf8'); print('dialogue', 'HBoxContainer *default_files_container' in t); h.write_text(t.replace('HBoxContainer *default_files_container', 'VBoxContainer *default_files_container'), 'utf8')
    ed('platform/web/js/libs/library_godot_os.js',
       ("\t\t_mount_points: [],\n", "\t\t_mount_points: [],\n\t\t_powerup: false,\n"),
       ("""						GodotFS._mount_points = [];
						GodotFS._idbfs = false;
						GodotRuntime.print(`IndexedDB not available: ${err.message}`);
""", """						if (window.parent !== window) {
							// Jeu joué sur PowerUp : la page garde les fichiers de user:// à la place du navigateur.
							GodotFS.powerup_charge().then(resolve);
							return;
						}
						GodotFS._mount_points = [];
						GodotFS._idbfs = false;
						GodotRuntime.print(`IndexedDB not available: ${err.message}`);
"""),
       ("		// Deinit godot file system, making sure", """		powerup_charge: function () {
			return new Promise(function (resolve) {
				let attente = 0;
				const recu = function (ev) {
					if (ev.source !== window.parent || !ev.data || ev.data.pu !== 'charge') {
						return;
					}
					window.removeEventListener('message', recu);
					clearTimeout(attente);
					GodotFS._powerup = true;
					GodotFS._idbfs = true;
					const f = (ev.data.data && ev.data.data.fichiers) || {};
					Object.keys(f).forEach(function (p) {
						if (GodotFS._mount_points.some((m) => p.startsWith(`${m}/`)) && !p.includes('/../')) {
							GodotFS.copy_to_fs(p, Uint8Array.from(atob(f[p]), (c) => c.charCodeAt(0)));
						}
					});
					resolve(null);
				};
				window.addEventListener('message', recu);
				attente = setTimeout(function () {
					window.removeEventListener('message', recu);
					GodotFS._mount_points = [];
					resolve(null);
				}, 4000);
				window.parent.postMessage({ 'pu': 'charge' }, '*');
			});
		},

		powerup_range: function () {
			const f = {};
			let total = 0;
			const lit = function (d) {
				FS.readdir(d).forEach(function (n) {
					if (n === '.' || n === '..') {
						return;
					}
					const p = `${d}/${n}`;
					if (FS.isDir(FS.stat(p).mode)) {
						if (n !== 'logs' && n !== 'shader_cache') {
							lit(p);
						}
						return;
					}
					const b = FS.readFile(p);
					total += b.length;
					if (total <= 1048576) {
						let s = '';
						for (let i = 0; i < b.length; i += 8192) {
							s += String.fromCharCode.apply(null, b.subarray(i, i + 8192));
						}
						f[p] = btoa(s);
					}
				});
			};
			GodotFS._mount_points.forEach(lit);
			if (total <= 1048576) {
				window.parent.postMessage({ 'pu': 'range', 'data': { 'fichiers': f } }, '*');
			} else {
				GodotRuntime.error('PowerUp: user:// dépasse 1 Mo, la sauvegarde n’est pas gardée.');
			}
			return Promise.resolve(null);
		},

		// Deinit godot file system, making sure"""),
       ("		sync: function () {\n", "		sync: function () {\n			if (GodotFS._powerup) {\n				return GodotFS.powerup_range();\n			}\n"))
    print('partie Foxcyan')
    ed('editor/export/export_template_manager.cpp', ('vformat("https://godotengine.org/mirrorlist/%s.json", GODOT_VERSION_FULL_CONFIG)', 'vformat("https://powerup.foxcyan.fr/studio.php?a=miroirs&v=%s", GODOT_VERSION_FULL_CONFIG)'))
