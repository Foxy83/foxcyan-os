def aller(u,att=9): sh(f"am start -a android.intent.action.VIEW -d '{u}' fr.foxcyan.mysurf"); time.sleep(att)
aller('https://fr.wikipedia.org/wiki/Renard',9); aller('https://surf.foxcyan.fr/',9); photo('surf')
va("Page d’accueil",3); photo('accueil2'); va('Menu',2); va('Paramètres',2); sh('input swipe 500 1500 500 700 400'); time.sleep(2); photo('parametres')
va('Sites visités',2); photo('coche'); sh('input keyevent 4'); time.sleep(2); photo('accueil3'); journal('fin')
