for u,nom in (('https://ftp.foxcyan.fr/index.php','https'),('http://neverssl.com/','http'),('https://fr.m.wikipedia.org/wiki/Renard','long')):
    sh(f"am start -a android.intent.action.VIEW -d '{u}' fr.foxcyan.mysurf"); time.sleep(14); photo(nom); print(nom, sh('pidof fr.foxcyan.mysurf'))
