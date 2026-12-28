def aller(u,att=9): sh(f"am start -a android.intent.action.VIEW -d '{u}' fr.foxcyan.mysurf"); time.sleep(att)
aller('https://www.google.com/',9); photo('google'); aller('https://social.foxcyan.fr/',9); photo('social'); va('Menu',2); va('Paramètres',2); sh('input swipe 500 1800 500 300 250'); time.sleep(2); photo('parametres'); sh('input keyevent 4'); time.sleep(1)
aller('https://www.dailymotion.com/',12); photo('video'); journal('avant youtube'); print(sh('dumpsys meminfo | grep -E "Free RAM|Used RAM|mysurf"'))
aller('https://m.youtube.com/',16); photo('youtube'); journal('youtube')
