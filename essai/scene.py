def aller(u,att=9): sh(f"am start -a android.intent.action.VIEW -d '{u}' fr.foxcyan.mysurf"); time.sleep(att)
aller('https://www.google.com/search?q=renard',12); photo('google'); sh('input swipe 500 1800 500 600 250'); time.sleep(2); photo('google2'); print(sh('dumpsys activity activities | grep -i mysurf | head -3'))
aller('https://www.google.com/',8); photo('google-accueil'); aller('https://surf.foxcyan.fr/jeu/',7); photo('site-jeu')
