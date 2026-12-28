@tool
extends Window
## Panneau Foxcyan de PowerEngine : connexion au Foxcyan ID, projets rangés dans MyCloud, code sur MyGit, publication sur PowerUp.

const SITE := "https://powerup.foxcyan.fr"
const MYGIT := "https://git.foxcyan.fr"
const GENRES := [["arcade", "Arcade"], ["platformer", "Plateformes"], ["rpg", "RPG"], ["action", "Action"], ["aventure", "Aventure"], ["puzzle", "Réflexion"], ["course", "Course"], ["strategie", "Stratégie"], ["simulation", "Simulation"], ["horreur", "Horreur"], ["autre", "Autre"]]
const VISIBILITES := [["public", "Tout le monde"], ["unlisted", "Ceux qui ont le lien"], ["private", "Moi seulement"]]
const IGNORE := [".godot", ".git", ".import", ".foxcyan"]

var ed: RefCounted
var gestionnaire := false

var site := SITE
var mygit := MYGIT
var bouton: Button
var c_direct: CheckButton
var l_direct: Label
var v_git: VBoxContainer
var git_champs := {}
var envoi_direct := false
var vus := {}
var empreintes := {}
var envoyes := {}
var conflit := false
var lance := false
var dernier_mot := ""
var reglages := ConfigFile.new()
var jeton := ""
var moi := {}
var projets := []
var jeux := []
var occupe := false
var arrete := false
var attente := 0

var tete: Label
var sous_tete: Label
var b_compte: Button
var vues := {}
var l_code: Label
var l_url := ""
var liste: ItemList
var b_ouvre: Button
var l_vide: Label
var barre: ProgressBar
var etat: Label
var boite_etat: PanelContainer
var b_etat: Button
var lien_etat := ""
var formulaire := {}
var couverture := ""
var apercu: TextureRect


func _init() -> void:
	title = "Foxcyan"
	visible = false
	wrap_controls = false
	transient = true
	close_requested.connect(hide)


func ouvre() -> void:
	if vues.is_empty():
		_construit()
	popup_centered(Vector2i(Vector2(760, 640) * ed.echelle()))
	if not occupe:
		_rafraichit()


func _lis_reglages() -> void:
	if lance:
		return
	lance = true
	site = OS.get_environment("POWERUP_SITE") if OS.get_environment("POWERUP_SITE") else SITE
	mygit = OS.get_environment("MYGIT_SITE") if OS.get_environment("MYGIT_SITE") else MYGIT
	reglages.load(_fichier_reglages())
	jeton = reglages.get_value("compte", "jeton", "")


# ---------------------------------------------------------------- interface

func _taille(l: Control, n: int) -> Control:
	l.add_theme_font_size_override("font_size", int(n * ed.echelle()))
	return l


func _texte(t: String, n := 0, couleur := "") -> Label:
	var l := Label.new()
	l.text = t
	l.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	if n:
		_taille(l, n)
	if couleur:
		l.add_theme_color_override("font_color", Color(couleur))
	return l


func _bouton(t: String, f: Callable, plein := false) -> Button:
	var b := Button.new()
	b.text = t
	b.custom_minimum_size = Vector2(0, 36) * ed.echelle()
	b.pressed.connect(f)
	if plein:
		for e in [["normal", "00e5ff"], ["hover", "7cf2ff"], ["pressed", "00b8d4"], ["disabled", "1c4550"]]:
			var s := StyleBoxFlat.new()
			s.bg_color = Color(e[1])
			s.set_corner_radius_all(int(8 * ed.echelle()))
			s.content_margin_left = 18 * ed.echelle()
			s.content_margin_right = s.content_margin_left
			b.add_theme_stylebox_override(e[0], s)
		for c in ["font_color", "font_hover_color", "font_pressed_color", "font_focus_color", "font_hover_pressed_color"]:
			b.add_theme_color_override(c, Color("02161b"))
		b.add_theme_color_override("font_disabled_color", Color("7fa3ad"))
	return b


func _colonne(ecart := 10) -> VBoxContainer:
	var v := VBoxContainer.new()
	v.add_theme_constant_override("separation", int(ecart * ed.echelle()))
	v.size_flags_vertical = Control.SIZE_EXPAND_FILL
	v.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	return v


func _marge(n: int, dedans: Control) -> MarginContainer:
	var m := MarginContainer.new()
	for c in ["left", "right", "top", "bottom"]:
		m.add_theme_constant_override("margin_" + c, int(n * ed.echelle()))
	m.add_child(dedans)
	return m


func _construit() -> void:
	auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
	_lis_reglages()
	min_size = Vector2i(Vector2(620, 520) * ed.echelle())

	var fond := Panel.new()
	fond.set_anchors_preset(Control.PRESET_FULL_RECT)
	add_child(fond)
	var page := _colonne(14)
	var m := _marge(20, page)
	m.set_anchors_preset(Control.PRESET_FULL_RECT)
	add_child(m)

	var haut := HBoxContainer.new()
	var noms := _colonne(2)
	tete = _taille(_texte("Foxcyan"), 20)
	sous_tete = _texte("", 0, "8fb0bb")
	noms.add_child(tete)
	noms.add_child(sous_tete)
	haut.add_child(noms)
	b_compte = _bouton("Se déconnecter", _deconnecte)
	b_compte.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	haut.add_child(b_compte)
	page.add_child(haut)

	vues["seul"] = _vue_connexion()
	vues["code"] = _vue_code()
	var onglets := TabContainer.new()
	onglets.size_flags_vertical = Control.SIZE_EXPAND_FILL
	onglets.add_child(_nomme(_marge(16, _vue_drive()), "MyCloud"))
	if not gestionnaire:
		var d := ScrollContainer.new()
		d.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
		var v := _marge(16, _vue_publie())
		v.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		d.add_child(v)
		onglets.add_child(_nomme(_marge(16, _vue_git()), "MyGit"))
		onglets.add_child(_nomme(d, "Publier sur PowerUp"))
	else:
		onglets.tabs_visible = false
	vues["ici"] = onglets
	for v in vues.values():
		page.add_child(v)

	boite_etat = PanelContainer.new()
	var ve := _colonne(6)
	var he := HBoxContainer.new()
	etat = _texte("")
	etat.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	he.add_child(etat)
	b_etat = _bouton("Ouvrir", _etat_bouton)
	b_etat.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	he.add_child(b_etat)
	ve.add_child(he)
	barre = ProgressBar.new()
	barre.max_value = 1.0
	barre.step = 0.001
	ve.add_child(barre)
	boite_etat.add_child(_marge(10, ve))
	boite_etat.visible = false
	page.add_child(boite_etat)
	_montre("")


func _nomme(c: Control, n: String) -> Control:
	c.name = n
	return c


func _vue_connexion() -> Control:
	var v := _colonne(14)
	v.alignment = BoxContainer.ALIGNMENT_CENTER
	var t := _taille(_texte("Tes jeux avec ton Foxcyan ID"), 22)
	t.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	v.add_child(t)
	var p := _texte("Range tes projets dans MyCloud, retrouve-les sur tous tes ordinateurs et publie tes jeux sur PowerUp.\nC’est gratuit, sans pub, et PowerEngine marche aussi sans compte.", 0, "a9c8d1")
	p.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	v.add_child(p)
	var b := _bouton("Se connecter", _connecte, true)
	b.size_flags_horizontal = Control.SIZE_SHRINK_CENTER
	v.add_child(b)
	return v


func _vue_code() -> Control:
	var v := _colonne(14)
	v.alignment = BoxContainer.ALIGNMENT_CENTER
	var t := _taille(_texte("Confirme dans ton navigateur"), 22)
	t.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	v.add_child(t)
	var p := _texte("Une page PowerUp vient de s’ouvrir. Vérifie qu’elle affiche ce code :", 0, "a9c8d1")
	p.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	v.add_child(p)
	l_code = _taille(_texte("", 0, "00e5ff"), 40)
	l_code.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	v.add_child(l_code)
	var h := HBoxContainer.new()
	h.alignment = BoxContainer.ALIGNMENT_CENTER
	h.add_child(_bouton("Annuler", _annule_code))
	h.add_child(_bouton("Rouvrir la page", func() -> void: OS.shell_open(l_url)))
	v.add_child(h)
	return v


func _vue_drive() -> Control:
	var v := _colonne()
	if not gestionnaire:
		var h := HBoxContainer.new()
		var p := _texte("Ou range une copie complète de « %s », quand tu veux." % _nom_projet(), 0, "a9c8d1")
		p.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		h.add_child(p)
		var b := _bouton("Ranger une copie", _range)
		b.size_flags_vertical = Control.SIZE_SHRINK_CENTER
		h.add_child(b)
		c_direct = CheckButton.new()
		c_direct.text = "Sauvegarder en temps réel dans MyCloud"
		c_direct.button_pressed = bool(_projet("direct", false))
		c_direct.toggled.connect(_direct_change)
		v.add_child(c_direct)
		l_direct = _texte("", 0, "8fb0bb")
		v.add_child(l_direct)
		l_direct.text = dernier_mot if dernier_mot else "Chaque fichier que tu enregistres part tout seul. Tes anciennes versions restent dans l’historique de MyCloud."
		var sep := HSeparator.new()
		v.add_child(sep)
		v.add_child(h)
		v.add_child(HSeparator.new())
	v.add_child(_taille(_texte("Tes projets dans MyCloud"), 16))
	liste = ItemList.new()
	liste.size_flags_vertical = Control.SIZE_EXPAND_FILL
	liste.item_selected.connect(func(_i: int) -> void: b_ouvre.disabled = false)
	liste.item_activated.connect(func(_i: int) -> void: _ouvre_projet())
	v.add_child(liste)
	l_vide = _texte("Aucun projet pour l’instant. " + ("Ouvre un projet, puis clique sur « Foxcyan » en haut à droite pour le ranger." if gestionnaire else "Le premier que tu ranges apparaît ici."), 0, "8fb0bb")
	l_vide.visible = false
	v.add_child(l_vide)
	b_ouvre = _bouton("Ouvrir ce projet", _ouvre_projet, gestionnaire)
	b_ouvre.disabled = true
	b_ouvre.size_flags_horizontal = Control.SIZE_SHRINK_END
	v.add_child(b_ouvre)
	return v


func _champ(v: Control, nom: String, titre: String, c: Control) -> Control:
	var b := _colonne(4)
	b.size_flags_vertical = Control.SIZE_FILL
	b.add_child(_texte(titre, 0, "a9c8d1"))
	c.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	b.add_child(c)
	v.add_child(b)
	formulaire[nom] = c
	return c


func _choix(l: Array) -> OptionButton:
	var o := OptionButton.new()
	for x in l:
		o.add_item(x[1])
	return o


func _vue_publie() -> Control:
	var v := _colonne(12)
	_champ(v, "jeu", "Quel jeu ?", _choix([["", "Nouveau jeu"]]))
	formulaire.jeu.item_selected.connect(func(_i: int) -> void: _remplit())
	var h := HBoxContainer.new()
	h.add_theme_constant_override("separation", int(12 * ed.echelle()))
	v.add_child(h)
	_champ(h, "titre", "Titre", LineEdit.new())
	formulaire.titre.max_length = 100
	_champ(h, "version", "Version", LineEdit.new())
	formulaire.version.get_parent().size_flags_stretch_ratio = 0.35
	_champ(v, "accroche", "En une phrase", LineEdit.new())
	formulaire.accroche.max_length = 180
	var d := TextEdit.new()
	d.custom_minimum_size = Vector2(0, 90) * ed.echelle()
	d.wrap_mode = TextEdit.LINE_WRAPPING_BOUNDARY
	_champ(v, "texte", "Présentation", d)
	var h2 := HBoxContainer.new()
	h2.add_theme_constant_override("separation", int(12 * ed.echelle()))
	v.add_child(h2)
	_champ(h2, "genre", "Genre", _choix(GENRES))
	_champ(h2, "visibilite", "Qui peut y jouer ?", _choix(VISIBILITES))
	_champ(v, "nouveautes", "Nouveautés de cette version", LineEdit.new())
	var c := HBoxContainer.new()
	c.add_theme_constant_override("separation", int(12 * ed.echelle()))
	apercu = TextureRect.new()
	apercu.custom_minimum_size = Vector2(142, 80) * ed.echelle()
	apercu.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	apercu.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	c.add_child(apercu)
	var cv := _colonne(6)
	cv.alignment = BoxContainer.ALIGNMENT_CENTER
	cv.add_child(_texte("Image du jeu : 1280 × 720 conseillé. Sans image choisie, l’icône du projet est utilisée.", 0, "a9c8d1"))
	var bc := _bouton("Choisir une image", _choisit_image)
	bc.size_flags_horizontal = Control.SIZE_SHRINK_BEGIN
	cv.add_child(bc)
	c.add_child(cv)
	v.add_child(c)
	var hv := HBoxContainer.new()
	hv.add_theme_constant_override("separation", int(18 * ed.echelle()))
	for x in [["web", "Jouable sur PowerUp", true], ["windows", "À installer sur Windows", false], ["linux", "À installer sur Linux", false]]:
		var k := CheckBox.new()
		k.text = x[1]
		k.button_pressed = x[2]
		formulaire[x[0]] = k
		hv.add_child(k)
	v.add_child(hv)
	var b := _bouton("Publier", _publie, true)
	b.size_flags_horizontal = Control.SIZE_SHRINK_END
	formulaire["bouton"] = b
	v.add_child(b)
	return v


func _montre(quoi: String) -> void:
	for k in vues:
		vues[k].visible = k == quoi
	b_compte.visible = quoi == "ici"
	sous_tete.visible = sous_tete.text != "" and quoi == "ici"


## Affiche ce qui se passe. avance < 0 : pas de barre.
func _dit(t: String, avance := -1.0, erreur := false, lien := "", bouton := "Ouvrir") -> void:
	if vues.is_empty(): # la fenêtre n’a jamais été ouverte
		return
	etat.text = t
	etat.add_theme_color_override("font_color", Color("ff9aa8" if erreur else "d6f1f8"))
	barre.visible = avance >= 0.0
	barre.value = maxf(avance, 0.0)
	lien_etat = lien
	b_etat.text = "Arrêter" if occupe and avance >= 0.0 else bouton
	b_etat.visible = lien != "" or (occupe and avance >= 0.0)
	boite_etat.visible = t != ""


func _etat_bouton() -> void:
	if occupe:
		arrete = true
	elif lien_etat != "":
		OS.shell_open(lien_etat)


func _debut() -> bool:
	if occupe:
		return false
	occupe = true
	arrete = false
	_dit("")
	if formulaire.has("bouton"):
		formulaire.bouton.disabled = true
	return true


func _fin(t := "", erreur := false, lien := "", bouton := "Ouvrir") -> void:
	occupe = false
	if formulaire.has("bouton"):
		formulaire.bouton.disabled = false
	_dit(t, -1.0, erreur, lien, bouton)


func _image() -> void:
	await get_tree().process_frame
	await get_tree().process_frame


# ---------------------------------------------------------------- réseau

func _fichier_reglages() -> String:
	return ed.dossier_config().path_join("foxcyan.cfg")


func _garde_reglages() -> void:
	reglages.save(_fichier_reglages())
	if OS.get_name() == "Linux":
		FileAccess.set_unix_permissions(_fichier_reglages(), FileAccess.UNIX_READ_OWNER | FileAccess.UNIX_WRITE_OWNER)


func _entetes(git := false) -> PackedStringArray:
	if git:
		return PackedStringArray(["X-MyBuild: PowerEngine", "Content-Type: application/json", "X-MyBuild-Jeton: " + str(reglages.get_value("compte", "git_jeton", ""))])
	var e := PackedStringArray(["X-PowerUp-Studio: 1", "Content-Type: application/json"])
	if jeton:
		e.append("X-PowerUp-Jeton: " + jeton)
	return e


func _rend(code: int, corps: String, git := false) -> Dictionary:
	var r: Variant = JSON.parse_string(corps) if corps.begins_with("{") else null
	if typeof(r) != TYPE_DICTIONARY:
		return {"ok": false, "message": "PowerUp ne répond pas. Vérifie ta connexion, puis réessaie."}
	if code == 401 and r.get("quoi") == "delie":
		if git:
			reglages.set_value("compte", "git_jeton", "")
			_garde_reglages()
		else:
			_oublie()
	return r


func _demande(a: String, corps := {}, git := false) -> Dictionary:
	var h := HTTPRequest.new()
	h.timeout = 120.0
	add_child(h)
	var r := {"ok": false, "message": "%s ne répond pas. Vérifie ta connexion, puis réessaie." % ("MyGit" if git else "PowerUp")}
	if h.request((mygit + "/appli.php?a=" if git else site + "/studio.php?a=") + a, _entetes(git), HTTPClient.METHOD_POST, JSON.stringify(corps)) == OK:
		var x: Array = await h.request_completed
		if x[0] == HTTPRequest.RESULT_SUCCESS:
			r = _rend(x[1], (x[3] as PackedByteArray).get_string_from_utf8(), git)
	h.queue_free()
	return r


## Envoie un fichier par morceaux, sans le charger en entier en mémoire.
func _envoie(suite: String, chemin: String, quoi: String, de := 0.0, a := 1.0, git := false, muet := false) -> Dictionary:
	var rate := {"ok": false, "message": "L’envoi a été coupé. Vérifie ta connexion, puis réessaie."}
	var f := FileAccess.open(chemin, FileAccess.READ)
	if not f:
		return {"ok": false, "message": "Impossible de lire le fichier à envoyer."}
	var total := f.get_length()
	var adresse := mygit if git else site
	var sur := adresse.begins_with("https://")
	var hote := adresse.get_slice("://", 1).get_slice("/", 0)
	var c := HTTPClient.new()
	if c.connect_to_host(hote.get_slice(":", 0), int(hote.get_slice(":", 1)) if ":" in hote else (443 if sur else 80), TLSOptions.client() if sur else null) != OK:
		return rate
	while c.get_status() in [HTTPClient.STATUS_RESOLVING, HTTPClient.STATUS_CONNECTING]:
		c.poll()
		await get_tree().process_frame
	if c.get_status() != HTTPClient.STATUS_CONNECTED:
		return rate
	var e := _entetes(git)
	e[1] = "Content-Type: application/octet-stream"
	e.append("Content-Length: %d" % total)
	if c.request_raw(HTTPClient.METHOD_PUT, ("/appli.php?a=" if git else "/studio.php?a=") + suite, e, PackedByteArray()) != OK:
		return rate
	c.poll() # l'en-tête part d'abord, le fichier ensuite
	var k := c.get_connection()
	var fait := 0
	var reste := PackedByteArray()
	while fait < total or not reste.is_empty():
		var t0 := Time.get_ticks_msec()
		while Time.get_ticks_msec() - t0 < 12 and (fait < total or not reste.is_empty()):
			if reste.is_empty():
				reste = f.get_buffer(65536)
				fait += reste.size()
				if reste.is_empty():
					return rate
			var p := k.put_partial_data(reste)
			if p[0] != OK:
				return rate
			if p[1] == 0:
				break
			reste = reste.slice(p[1])
		if arrete:
			c.close()
			return {"ok": false, "message": "Arrêté."}
		if not muet:
			_dit("%s : %s sur %s" % [quoi, _poids(fait), _poids(total)], de + (a - de) * float(fait) / maxi(total, 1))
		await get_tree().process_frame
	if not muet:
		_dit(quoi + " : vérification…", a)
	var limite := Time.get_ticks_msec() + 180000
	c.poll()
	while c.get_status() == HTTPClient.STATUS_REQUESTING:
		c.poll()
		await get_tree().process_frame
		if Time.get_ticks_msec() > limite or arrete:
			return rate
	var corps := PackedByteArray()
	while c.get_status() == HTTPClient.STATUS_BODY:
		c.poll()
		corps.append_array(c.read_response_body_chunk())
		await get_tree().process_frame
	return _rend(c.get_response_code(), corps.get_string_from_utf8(), git)


## Reçoit un fichier directement sur le disque.
func _recoit(url: String, corps: Dictionary, vers: String, quoi: String, taille := 0) -> String:
	var h := HTTPRequest.new()
	h.download_file = vers
	h.use_threads = true
	add_child(h)
	var fini := [false, 0, 0]
	h.request_completed.connect(func(r: int, code: int, _e: PackedStringArray, _c: PackedByteArray) -> void: fini.assign([true, r, code]))
	var err := h.request(url, _entetes() if url.begins_with(site + "/studio.php") else PackedStringArray(), HTTPClient.METHOD_POST if corps else HTTPClient.METHOD_GET, JSON.stringify(corps) if corps else "")
	while err == OK and not fini[0]:
		var n := h.get_downloaded_bytes()
		var t := taille if taille else maxi(h.get_body_size(), 1)
		_dit("%s : %s sur %s" % [quoi, _poids(n), _poids(t)], clampf(float(n) / t, 0.0, 1.0))
		if arrete:
			h.cancel_request()
			h.queue_free()
			return "Arrêté."
		await get_tree().process_frame
	h.queue_free()
	return "" if err == OK and fini[1] == HTTPRequest.RESULT_SUCCESS and fini[2] == 200 else "Le téléchargement a été coupé. Vérifie ta connexion, puis réessaie."


func _poids(n: int) -> String:
	return ("%.1f Mo" % (n / 1048576.0) if n < 1048576000 else "%.2f Go" % (n / 1073741824.0)).replace(".", ",") if n >= 104858 else "%d Ko" % ceili(n / 1024.0)


# ---------------------------------------------------------------- compte

func _rafraichit() -> void:
	if not jeton:
		_montre("seul")
		return
	_montre("ici")
	if moi.is_empty():
		tete.text = "Foxcyan"
		sous_tete.text = "Connexion…"
		_montre("ici")
	var r := await _demande("moi")
	if not jeton:
		return
	if not r.ok:
		_dit(r.message, -1.0, true)
		return
	moi = r
	tete.text = r.nom
	sous_tete.text = "MyCloud : %s sur %s" % [_poids(int(r.utilise)), _poids(int(r.quota))]
	_montre("ici")
	await _charge_projets()
	if not gestionnaire:
		await _charge_jeux()


func _connecte() -> void:
	_dit("")
	var nom := OS.get_environment("COMPUTERNAME") if OS.get_name() == "Windows" else ""
	if not nom and OS.get_name() == "Linux" and FileAccess.file_exists("/etc/hostname"):
		nom = FileAccess.get_file_as_string("/etc/hostname").strip_edges()
	var r := await _demande("demande", {"nom": "%s (%s)" % [nom if nom else "Ordinateur", OS.get_distribution_name() if OS.get_name() == "Linux" else OS.get_name()]})
	if not r.ok:
		_dit(r.message, -1.0, true)
		return
	l_code.text = r.code
	l_url = r.url
	_montre("code")
	OS.shell_open(l_url)
	attente += 1
	var moi_meme := attente
	while moi_meme == attente:
		await get_tree().create_timer(2.0).timeout
		if moi_meme != attente:
			return
		var x := await _demande("attend", {"secret": r.secret})
		if moi_meme != attente:
			return
		if x.get("etat") == "relie":
			jeton = x.jeton
			reglages.set_value("compte", "jeton", jeton)
			_garde_reglages()
			grab_focus()
			if not gestionnaire:
				_suit_projet()
			_rafraichit()
			return
		if x.get("quoi") == "expire":
			_montre("seul")
			_dit("Le code a expiré, ou la demande a été refusée.", -1.0, true)
			return


func _annule_code() -> void:
	attente += 1
	_montre("seul")


func _oublie() -> void:
	jeton = ""
	moi = {}
	if reglages.has_section("compte"):
		reglages.erase_section("compte")
	_garde_reglages()
	_montre("seul")


func _deconnecte() -> void:
	if occupe:
		return
	b_compte.disabled = true
	await _demande("delie")
	b_compte.disabled = false
	_oublie()
	_dit("")


# ---------------------------------------------------------------- MyCloud

func _nom_projet() -> String:
	var n := str(ProjectSettings.get_setting("application/config/name", "")).strip_edges()
	return n if n else "Mon jeu"


func _charge_projets() -> void:
	var r := await _demande("projets")
	if not r.ok:
		return
	projets = r.projets
	liste.clear()
	for p in projets:
		var d := Time.get_datetime_dict_from_unix_time(Time.get_unix_time_from_datetime_string(p.date) + Time.get_time_zone_from_system().bias * 60)
		liste.add_item("%s%s   ·   %02d/%02d/%d à %02d:%02d   ·   %s" % [p.nom, " (en temps réel)" if p.get("direct", false) else "", d.day, d.month, d.year, d.hour, d.minute, _poids(int(p.taille))])
	liste.visible = not projets.is_empty()
	l_vide.visible = projets.is_empty()
	b_ouvre.visible = liste.visible
	b_ouvre.disabled = true


func _parcourt(dossier: String, prefixe: String, r: Dictionary) -> void:
	var d := DirAccess.open(dossier)
	if not d:
		return
	d.include_hidden = true
	for f in d.get_files():
		if not f.ends_with(".tmp") and f != ".DS_Store":
			r[prefixe + f] = dossier.path_join(f)
	for s in d.get_directories():
		if not s in IGNORE and not d.is_link(s) and not (prefixe == "android/" and s == "build"):
			_parcourt(dossier.path_join(s), prefixe + s + "/", r)


func _range() -> void:
	if not _debut():
		return
	EditorInterface.save_all_scenes()
	_dit("Préparation du projet…", 0.0)
	await _image()
	var f := {}
	_parcourt(ProjectSettings.globalize_path("res://").trim_suffix("/"), "", f)
	var z: String = ed.dossier_cache().path_join("projet.powerup.zip")
	if ed.zippe(z, f, PackedStringArray()) != OK:
		_fin("Impossible de préparer le projet : vérifie qu’il reste de la place sur ton disque.", true)
		return
	var r := await _envoie("depose&nom=" + _nom_projet().uri_encode(), z, "Envoi dans MyCloud")
	DirAccess.remove_absolute(z)
	if not r.ok:
		_fin(r.message, true)
		return
	_fin("« %s » est rangé dans MyCloud." % _nom_projet(), false, r.url, "Voir dans MyCloud")
	_charge_projets()


func _ouvre_projet() -> void:
	var s := liste.get_selected_items()
	if s.is_empty() or not _debut():
		return
	var p: Dictionary = projets[s[0]]
	var z: String = ed.dossier_cache().path_join("ouvre.powerup.zip")
	var e := await _recoit(site + "/studio.php?a=prends", {"id": p.id, "direct": p.get("direct", false)}, z, "Téléchargement", int(p.taille))
	if e:
		_fin(e, true)
		return
	var racine := OS.get_system_dir(OS.SYSTEM_DIR_DOCUMENTS)
	if not racine:
		racine = OS.get_environment("USERPROFILE") if OS.get_name() == "Windows" else OS.get_environment("HOME")
	racine = racine.path_join("PowerEngine")
	var nom := str(p.nom).validate_filename()
	var dossier := racine.path_join(nom)
	var n := 2
	while DirAccess.dir_exists_absolute(dossier):
		dossier = racine.path_join("%s %d" % [nom, n])
		n += 1
	_dit("Installation du projet…", 1.0)
	await _image()
	var err: int = ed.dezippe(z, dossier)
	DirAccess.remove_absolute(z)
	if err != OK or not FileAccess.file_exists(dossier.path_join("project.godot")):
		_fin("Ce projet n’a pas pu être ouvert : le fichier est abîmé ou le disque est plein.", true)
		return
	if p.get("direct", false): # il reprend la sauvegarde en temps réel là où elle en est
		DirAccess.make_dir_absolute(dossier.path_join(".foxcyan"))
		var c := ConfigFile.new()
		c.set_value("projet", "direct", true)
		c.set_value("projet", "direct_id", int(p.id))
		c.set_value("projet", "direct_rev", int(p.rev))
		c.save(dossier.path_join(".foxcyan/nouveau.cfg"))
	OS.create_instance(["--editor", "--path", dossier])
	_fin("« %s » s’ouvre dans une nouvelle fenêtre. Il est dans %s." % [p.nom, dossier], false, dossier, "Voir le dossier")


# ---------------------------------------------------------------- publication

func _cle_projet() -> String:
	return "projet-" + ProjectSettings.globalize_path("res://").md5_text()


func _charge_jeux() -> void:
	var r := await _demande("jeux")
	if not r.ok:
		return
	jeux = r.jeux
	var o: OptionButton = formulaire.jeu
	o.clear()
	o.add_item("Nouveau jeu")
	var pub: String = reglages.get_value(_cle_projet(), "pub", "")
	for i in jeux.size():
		o.add_item("Mettre à jour « %s »" % jeux[i].titre)
		if jeux[i].pub == pub:
			o.select(i + 1)
	_remplit()


func _remplit() -> void:
	var i: int = formulaire.jeu.selected - 1
	var g: Dictionary = jeux[i] if i >= 0 else {}
	formulaire.titre.text = g.get("titre", _nom_projet())
	formulaire.accroche.text = g.get("accroche", "")
	formulaire.texte.text = g.get("texte", str(ProjectSettings.get_setting("application/config/description", "")))
	formulaire.version.text = _suivante(g.version) if g else (str(ProjectSettings.get_setting("application/config/version", "")) if ProjectSettings.get_setting("application/config/version", "") else "1.0.0")
	formulaire.nouveautes.text = "" if g else "Première version"
	for x in [["genre", GENRES], ["visibilite", VISIBILITES]]:
		for j in x[1].size():
			if x[1][j][0] == g.get(x[0], x[1][0][0]):
				formulaire[x[0]].select(j)
	formulaire.bouton.text = "Publier la mise à jour" if g else "Publier"
	if not couverture:
		var ic := str(ProjectSettings.get_setting("application/config/icon", ""))
		var t: Variant = load(ic) if ic and ResourceLoader.exists(ic) else null
		apercu.texture = t if t is Texture2D else null


func _suivante(v: String) -> String:
	var p := v.split(".")
	if p.is_empty() or not p[-1].is_valid_int():
		return v
	p[-1] = str(int(p[-1]) + 1)
	return ".".join(p)


func _choisit_image() -> void:
	var d := FileDialog.new()
	d.access = FileDialog.ACCESS_FILESYSTEM
	d.file_mode = FileDialog.FILE_MODE_OPEN_FILE
	d.use_native_dialog = true
	d.filters = PackedStringArray(["*.png, *.jpg, *.jpeg, *.webp;Images"])
	d.current_dir = ProjectSettings.globalize_path("res://")
	add_child(d)
	d.file_selected.connect(func(f: String) -> void:
		var i := Image.load_from_file(f)
		if i:
			couverture = f
			apercu.texture = ImageTexture.create_from_image(i))
	d.visibility_changed.connect(func() -> void:
		if not d.visible:
			d.queue_free())
	d.popup_centered(Vector2i(Vector2(900, 600) * ed.echelle()))


## Installe les fichiers qui servent à fabriquer un jeu, une seule fois par version du studio.
func _modeles(cibles: Array) -> String:
	var manque := {}
	var r := {}
	var ou: String = ed.dossier_modeles()
	for c in cibles:
		if not FileAccess.file_exists(ou.path_join({"web": "web_nothreads_release.zip", "windows": "windows_release_x86_64.exe", "linux": "linux_release.x86_64"}[c])):
			if r.is_empty():
				r = await _demande("modeles")
				if not r.ok:
					return r.message
				if r.get("version") != ed.version_modeles():
					return "Une nouvelle version de PowerEngine est sortie. Installe-la depuis engine.foxcyan.fr, puis recommence."
			for f in r.fichiers.get(c, []):
				manque[f.nom] = f
	DirAccess.make_dir_recursive_absolute(ou)
	for f in manque.values():
		var t := ou.path_join("telechargement.tmp")
		var e := await _recoit(f.url, {}, t, "Installation des outils de publication", int(f.taille))
		if e:
			return e
		if FileAccess.get_sha256(t) != f.sha:
			DirAccess.remove_absolute(t)
			return "Un outil de publication est arrivé abîmé. Recommence."
		DirAccess.rename_absolute(t, ou.path_join(f.nom))
	if not manque.is_empty():
		var v := FileAccess.open(ou.path_join("version.txt"), FileAccess.WRITE)
		v.store_string(ed.version_modeles())
	return ""


func _vide(d: String) -> void:
	var x := DirAccess.open(d)
	if x:
		for f in x.get_files():
			x.remove(f)


func _publie() -> void:
	var titre: String = formulaire.titre.text.strip_edges()
	var cibles := ["web", "windows", "linux"].filter(func(c: String) -> bool: return formulaire[c].button_pressed)
	if titre == "":
		_dit("Donne un titre à ton jeu.", -1.0, true)
		return
	if cibles.is_empty():
		_dit("Choisis au moins une version à publier.", -1.0, true)
		return
	if str(ProjectSettings.get_setting("application/run/main_scene", "")) == "":
		_dit("Choisis d’abord la scène de départ : Projet > Paramètres du projet > Application > Exécuter > Scène principale.", -1.0, true)
		return
	if not _debut():
		return
	EditorInterface.save_all_scenes()
	var e := await _modeles(cibles)
	if e:
		_fin(e, true)
		return
	var base: String = ed.dossier_cache().path_join("powerup-publication")
	var fichiers := {}
	var nom := titre.validate_filename().replace(".", "")
	for c in cibles:
		var d := base.path_join(c)
		DirAccess.make_dir_recursive_absolute(d)
		_vide(d)
		_dit({"web": "Fabrication de la version pour navigateur…", "windows": "Fabrication de la version Windows…", "linux": "Fabrication de la version Linux…"}[c], 0.0)
		await _image()
		var r: Dictionary
		if c == "web":
			r = ed.exporte("Web", d.path_join("index.html"), {"vram_texture_compression/for_mobile": bool(ProjectSettings.get_setting("rendering/textures/vram_compression/import_etc2_astc", false)), "html/canvas_resize_policy": 2})
		else:
			var exe := d.path_join(nom + (".exe" if c == "windows" else ".x86_64"))
			r = ed.exporte("Windows" if c == "windows" else "Linux", exe, {"binary_format/embed_pck": true, "binary_format/architecture": "x86_64", "application/product_name": titre})
			if r.ok:
				var l := {}
				for f in DirAccess.get_files_at(d):
					l[f] = d.path_join(f)
				var z := base.path_join(c + ".zip")
				r = {"ok": ed.zippe(z, l, PackedStringArray([exe.get_file()])) == OK, "message": "Le disque est plein."}
				fichiers["pc/" + c + ".zip"] = z
		if not r.ok:
			_fin("La fabrication a échoué. " + str(r.get("message", "")), true)
			return
		if c == "web":
			for f in DirAccess.get_files_at(d):
				fichiers["web/" + f] = d.path_join(f)
		if arrete:
			_fin("Arrêté.")
			return
	var im: Image = null
	if couverture:
		im = Image.load_from_file(couverture)
	elif apercu.texture:
		im = apercu.texture.get_image()
	if im:
		if im.is_compressed():
			im.decompress()
		if im.get_width() > 1280:
			im.resize(1280, roundi(1280.0 * im.get_height() / im.get_width()), Image.INTERPOLATE_LANCZOS)
		im.save_png(base.path_join("couverture.png"))
		fichiers["couverture.png"] = base.path_join("couverture.png")
	_dit("Vérification…", 0.0)
	await _image()
	var l2 := []
	var chemins := {}
	for p in fichiers:
		var s := FileAccess.get_sha256(fichiers[p])
		var t := FileAccess.open(fichiers[p], FileAccess.READ).get_length()
		l2.append({"p": p, "sha": s, "taille": t})
		chemins[s] = [fichiers[p], t]
	var i: int = formulaire.jeu.selected - 1
	var corps := {"pub": jeux[i].pub if i >= 0 else "", "fichiers": l2, "titre": titre, "accroche": formulaire.accroche.text, "texte": formulaire.texte.text, "genre": GENRES[formulaire.genre.selected][0], "visibilite": VISIBILITES[formulaire.visibilite.selected][0], "version": formulaire.version.text, "nouveautes": formulaire.nouveautes.text}
	var r2 := await _demande("jeu_debut", corps)
	if not r2.ok:
		_fin(r2.message, true)
		return
	var total := 1
	for s in r2.manque:
		total += chemins[s][1]
	var fait := 0
	for s in r2.manque:
		var x := await _envoie("jeu_fichier&sha=" + s, chemins[s][0], "Envoi du jeu", float(fait) / total, float(fait + chemins[s][1]) / total)
		if not x.ok:
			_fin(x.message, true)
			return
		fait += chemins[s][1]
	_dit("Mise en ligne…", 1.0)
	var r3 := await _demande("jeu_fin", corps)
	if not r3.ok:
		_fin(r3.message, true)
		return
	reglages.set_value(_cle_projet(), "pub", r3.pub)
	_garde_reglages()
	_fin("« %s » est en ligne." % titre, false, r3.url, "Voir la page du jeu")
	_charge_jeux()


# ---------------------------------------------------------------- ce projet : temps réel et MyGit

func _projet(cle: String, defaut: Variant) -> Variant:
	return reglages.get_value(_cle_projet(), cle, defaut)


func _note_projet(cle: String, v: Variant) -> void:
	reglages.set_value(_cle_projet(), cle, v)
	_garde_reglages()


func _racine() -> String:
	return ProjectSettings.globalize_path("res://").trim_suffix("/")


## Appelé à l'ouverture d'un projet : reprend les choix faits dans la fenêtre « Nouveau projet ».
func demarre() -> void:
	_lis_reglages()
	var n := _racine().path_join(".foxcyan/nouveau.cfg")
	if FileAccess.file_exists(n):
		var c := ConfigFile.new()
		if c.load(n) == OK:
			for k in c.get_section_keys("projet") if c.has_section("projet") else []:
				reglages.set_value(_cle_projet(), k, c.get_value("projet", k))
			_garde_reglages()
		DirAccess.remove_absolute(n)
		DirAccess.remove_absolute(_racine().path_join(".foxcyan"))
	var t := Timer.new()
	t.wait_time = 4.0
	t.timeout.connect(_direct_tour)
	add_child(t)
	t.start()
	if not _projet("direct", false) and not _projet("git", ""):
		return
	if jeton:
		_suit_projet()
	elif _projet("direct", false) or not _projet("git_id", 0):
		_direct_dit("")
		ouvre()
		_dit("Connecte ton Foxcyan ID : la sauvegarde de ce projet commence juste après.")


func _suit_projet() -> void:
	if _projet("git", "") and not _projet("git_id", 0):
		await get_tree().create_timer(3.0).timeout # laisse le projet finir de s'ouvrir
		await _git_envoie("Premier envoi")


func _direct_dit(t: String, erreur := false) -> void:
	if t:
		dernier_mot = t
	if l_direct:
		l_direct.text = t if t else l_direct.text
		l_direct.add_theme_color_override("font_color", Color("ff9aa8" if erreur else "8fb0bb"))
	if bouton:
		var a := "Foxcyan"
		if _projet("direct", false):
			a = "MyCloud : en attente" if erreur else ("MyCloud : envoi…" if envoi_direct else ("MyCloud : à jour" if not envoyes.is_empty() else "MyCloud"))
		bouton.text = a
		bouton.tooltip_text = t if t and _projet("direct", false) else "Tes projets dans MyCloud et MyGit, et la publication sur PowerUp"


func _direct_change(oui: bool) -> void:
	_note_projet("direct", oui)
	conflit = false
	vus = {}
	envoyes = {}
	_direct_dit("La sauvegarde démarre…" if oui else "La sauvegarde en temps réel est coupée. Ce qui est déjà dans MyCloud y reste.")


## Date et taille de chaque fichier. Tourne à part, pour ne jamais ralentir l'éditeur.
func _regarde(racine: String, r: Dictionary) -> void:
	var f := {}
	_parcourt(racine, "", f)
	for p in f:
		var x := FileAccess.open(f[p], FileAccess.READ)
		if x:
			r[p] = [FileAccess.get_modified_time(f[p]), x.get_length()]


func _empreinte_tous(racine: String, l: Array, r: Dictionary) -> void:
	for p in l:
		r[p] = FileAccess.get_sha256(racine.path_join(p))


func _attends(f: Callable) -> void:
	var t := WorkerThreadPool.add_task(f)
	while not WorkerThreadPool.is_task_completed(t):
		await get_tree().process_frame
	WorkerThreadPool.wait_for_task_completion(t)


func _direct_tour() -> void:
	if envoi_direct or conflit or occupe or not jeton or not _projet("direct", false):
		return
	envoi_direct = true
	var ici := {}
	await _attends(_regarde.bind(_racine(), ici))
	if ici == vus and ici != envoyes and not ici.is_empty(): # plus rien ne bouge depuis un tour : on peut envoyer
		await _direct_envoie(ici, false)
	vus = ici
	envoi_direct = false
	if ici == envoyes:
		_direct_dit("")


func _direct_envoie(ici: Dictionary, force: bool) -> void:
	_direct_dit("Envoi des changements…")
	var refaire := []
	for p in ici:
		if not empreintes.has(p) or empreintes[p][0] != ici[p]:
			refaire.append(p)
	var h := {}
	await _attends(_empreinte_tous.bind(_racine(), refaire, h))
	for p in h:
		empreintes[p] = [ici[p], h[p]]
	var l := []
	for p in ici:
		if empreintes[p][1]:
			l.append({"p": p, "sha": empreintes[p][1]})
	var r := await _demande("direct_debut", {"nom": _nom_projet(), "projet": _projet("direct_id", 0), "rev": _projet("direct_rev", 0), "force": force, "fichiers": l})
	if not r.ok:
		_direct_dit(r.message, true)
		return
	if r.get("conflit", false):
		conflit = true
		_direct_dit("Ce projet a changé sur un autre ordinateur. Choisis la version à garder.", true)
		_demande_version(r)
		return
	_note_projet("direct_id", int(r.projet))
	var n := 0
	for p in r.manque:
		n += 1
		_direct_dit("Envoi : %d sur %d" % [n, r.manque.size()])
		var x := await _envoie("direct_fichier&projet=%d&sha=%s&p=%s" % [int(r.projet), empreintes[p][1], str(p).uri_encode()], _racine().path_join(p), "", 0.0, 1.0, false, true)
		if not x.ok:
			empreintes.erase(p)
			_direct_dit(x.message, true)
			return
	var c := []
	for x in l:
		c.append(x.p)
	var f := await _demande("direct_fin", {"projet": r.projet, "chemins": c})
	if not f.ok:
		_direct_dit(f.message, true)
		return
	_note_projet("direct_rev", int(f.rev))
	envoyes = ici
	envoi_direct = false
	var t := Time.get_time_dict_from_system()
	_direct_dit("Tout est dans MyCloud, à %02d:%02d." % [t.hour, t.minute])


func _demande_version(r: Dictionary) -> void:
	var d := ConfirmationDialog.new()
	d.title = "Deux versions de ce projet"
	d.dialog_text = "« %s » a changé dans MyCloud depuis un autre ordinateur.\n\nGarder la version ouverte ici ? L’autre reste dans l’historique de MyCloud.\nPour prendre l’autre, ferme cette fenêtre puis ouvre le projet depuis la liste MyCloud." % _nom_projet()
	d.ok_button_text = "Garder celle d’ici"
	d.cancel_button_text = "Plus tard"
	add_child(d)
	d.confirmed.connect(func() -> void:
		conflit = false
		envoi_direct = true
		var ici := {}
		await _attends(_regarde.bind(_racine(), ici))
		await _direct_envoie(ici, true)
		envoi_direct = false)
	d.visibility_changed.connect(func() -> void:
		if not d.visible:
			d.queue_free())
	if not visible:
		ouvre()
	d.popup_centered(Vector2i(Vector2(520, 220) * ed.echelle()))


# ---------------------------------------------------------------- MyGit

func _vue_git() -> Control:
	v_git = _colonne(12)
	_peins_git()
	return v_git


func _nom_depot(n: String) -> String:
	var r := ""
	const AVEC := "àâäáãéèêëíìîïóòôöõúùûüçñÀÂÄÁÉÈÊËÎÏÔÖÙÛÜÇ"
	const SANS := "aaaaaeeeeiiiiooooouuuucnAAAAEEEEIIOOUUUC"
	for c in n:
		var i := AVEC.find(c)
		if i >= 0:
			c = SANS[i]
		r += c if (c >= "a" and c <= "z") or (c >= "A" and c <= "Z") or (c >= "0" and c <= "9") or c in "._-" else "-"
	while "--" in r:
		r = r.replace("--", "-")
	return r.lstrip("-.").rstrip("-.").left(60)


func _peins_git() -> void:
	for c in v_git.get_children():
		c.queue_free()
	git_champs = {}
	if not _projet("git_id", 0):
		v_git.add_child(_texte("Garde le code de « %s » dans un dépôt MyGit : chaque envoi devient une étape où tu peux revenir." % _nom_projet(), 0, "a9c8d1"))
		var g := formulaire
		formulaire = git_champs
		_champ(v_git, "nom", "Nom du dépôt", LineEdit.new())
		git_champs.nom.text = str(_projet("git", "")) if _projet("git", "") else _nom_depot(_nom_projet())
		formulaire = g
		var k := CheckBox.new()
		k.text = "Public : tout le monde peut voir le code"
		k.button_pressed = bool(_projet("git_public", false))
		git_champs["public"] = k
		v_git.add_child(k)
		var b := _bouton("Créer le dépôt", func() -> void:
			_note_projet("git", git_champs.nom.text.strip_edges())
			_note_projet("git_public", git_champs.public.button_pressed)
			_git_envoie("Premier envoi"), true)
		b.size_flags_horizontal = Control.SIZE_SHRINK_END
		v_git.add_child(b)
		return
	var h := HBoxContainer.new()
	var t := _texte("Dépôt : " + str(_projet("git", "")), 0, "a9c8d1")
	t.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	h.add_child(t)
	h.add_child(_bouton("Voir sur MyGit", func() -> void: OS.shell_open(str(_projet("git_url", mygit)))))
	v_git.add_child(h)
	var g2 := formulaire
	formulaire = git_champs
	_champ(v_git, "message", "Qu’est-ce qui change ?", LineEdit.new())
	formulaire = g2
	git_champs.message.placeholder_text = "Nouveau niveau, saut corrigé…"
	git_champs.message.text_submitted.connect(func(x: String) -> void: _git_envoie(x))
	var b2 := _bouton("Envoyer sur MyGit", func() -> void: _git_envoie(git_champs.message.text), true)
	b2.size_flags_horizontal = Control.SIZE_SHRINK_END
	v_git.add_child(b2)


func _sha_git(racine: String, l: Array, r: Dictionary) -> void:
	for p in l:
		var f := FileAccess.open(racine.path_join(p), FileAccess.READ)
		if not f:
			continue
		var c := HashingContext.new()
		c.start(HashingContext.HASH_SHA1)
		var tete := ("blob %d" % f.get_length()).to_ascii_buffer()
		tete.append(0)
		c.update(tete)
		var n := f.get_length()
		while f.get_position() < n:
			c.update(f.get_buffer(1048576))
		r[p] = [c.finish().hex_encode(), n]


func _git_envoie(message: String, force := false) -> void:
	if not jeton:
		ouvre()
		return
	if not _debut():
		return
	EditorInterface.save_all_scenes()
	_dit("Lecture du projet…", 0.0)
	if not reglages.get_value("compte", "git_jeton", ""):
		var j := await _demande("git_jeton")
		if not j.ok:
			_fin(j.message, true)
			return
		reglages.set_value("compte", "git_jeton", j.jeton)
		_garde_reglages()
	var f := {}
	_parcourt(_racine(), "", f)
	var h := {}
	await _attends(_sha_git.bind(_racine(), f.keys(), h))
	var l := []
	var ou := {}
	for p in h:
		if h[p][1] > 95 * 1048576:
			_fin("« %s » dépasse 95 Mo, le maximum sur MyGit. Sors ce fichier du projet, ou garde-le seulement dans MyCloud." % p, true)
			return
		l.append({"p": p, "sha": h[p][0]})
		ou[h[p][0]] = f[p]
	var corps := {"depot_id": _projet("git_id", 0), "nom": _projet("git", ""), "titre": _nom_projet(), "public": _projet("git_public", false), "base": _projet("git_sha", ""), "fichiers": l}
	var r := await _demande("code_debut", corps, true)
	if not r.ok:
		_fin(r.message, true)
		if v_git and visible:
			_peins_git()
		elif not _projet("git_id", 0):
			ouvre()
			_dit(r.message, -1.0, true)
		return
	_note_projet("git_id", int(r.depot_id))
	_note_projet("git", str(r.depot).get_file())
	_note_projet("git_url", r.url)
	if not r.conflits.is_empty() and not force:
		_fin("Changé ici et sur MyGit : " + ", ".join(PackedStringArray(r.conflits)), true)
		_git_conflit(message, r.conflits)
		return
	for i in r.manque.size():
		var s: String = r.manque[i]
		var x := await _envoie("code_blob&depot_id=%d&sha=%s" % [int(r.depot_id), s], ou[s], "Envoi sur MyGit", float(i) / r.manque.size(), float(i + 1) / r.manque.size(), true)
		if not x.ok:
			_fin(x.message, true)
			return
	corps.depot_id = r.depot_id
	corps["message"] = message
	corps["force"] = force
	var c := await _demande("code_commit", corps, true)
	if not c.ok:
		_fin(c.message, true)
		return
	_note_projet("git_sha", c.base)
	_fin("Rien n’a changé depuis le dernier envoi." if c.get("rien", false) else "C’est sur MyGit." + (" Des fichiers modifiés en ligne ont été gardés." if int(c.get("garde", 0)) else ""), false, c.url, "Voir sur MyGit")
	if v_git:
		_peins_git()


func _git_conflit(message: String, l: Array) -> void:
	var d := ConfirmationDialog.new()
	d.title = "Changé des deux côtés"
	d.dialog_text = "Ces fichiers ont changé ici et sur MyGit :\n\n%s\n\nEnvoyer la version d’ici ? L’autre reste dans l’historique du dépôt." % "\n".join(PackedStringArray(l))
	d.ok_button_text = "Envoyer celle d’ici"
	d.cancel_button_text = "Annuler"
	add_child(d)
	d.confirmed.connect(func() -> void: _git_envoie(message, true))
	d.visibility_changed.connect(func() -> void:
		if not d.visible:
			d.queue_free())
	d.popup_centered()
