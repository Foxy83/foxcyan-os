#pragma once

#include "core/object/class_db.h"
#include "core/object/object.h"

/** Ce qu'un jeu peut demander à PowerUp : classement et succès. Sans effet hors de PowerUp et d’Arcade. */
class Foxcyan : public Object {
	GDCLASS(Foxcyan, Object);
	static Foxcyan *singleton;

protected:
	static void _bind_methods();

public:
	static Foxcyan *get_singleton() { return singleton; }
	bool is_on_powerup() const;
	void submit_score(int64_t p_score);
	void unlock_trophy(const String &p_id, const String &p_title);
	Foxcyan() { singleton = this; }
	~Foxcyan() { singleton = nullptr; }
};
