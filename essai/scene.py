def aller(u,att=9): sh(f"am start -a android.intent.action.VIEW -d '{u}' fr.foxcyan.mysurf"); time.sleep(att)
aller('https://www.google.com/search?q=renard',12); photo('google'); journal('clair')
sh('cmd uimode night yes'); time.sleep(4); aller('https://www.google.com/search?q=foxcyan',12); photo('google-nuit'); journal('nuit')
