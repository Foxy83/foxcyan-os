"""Fabrique un fichier de chaque genre et essaie chaque part de la roue, avec le vrai moteur."""
import sys,os,subprocess,tempfile; sys.dont_write_bytecode=True; sys.path.insert(0,os.environ.get('PG','/tmp/fosg/pg')); os.environ.setdefault('MYDROP_MOTEUR','/tmp/filee/app/filee-cli')
import moteur as M
T=tempfile.mkdtemp(); sh=lambda c:subprocess.run(c,shell=True,cwd=T,capture_output=True)
sh("M=$(command -v magick || command -v convert); $M -size 800x600 plasma: a.png; $M a.png a.jpg; ffmpeg -y -f lavfi -i testsrc=d=2:s=320x240:r=12 -f lavfi -i sine=d=2 -shortest v.mp4; ffmpeg -y -f lavfi -i sine=d=3 s.wav; printf '# T\\n\\nBonjour é\\n' > n.md; printf 'a,b\\n1,2\\n' > d.csv; printf '{\"a\":[1,2]}' > j.json; printf '1\\n00:00:01,000 --> 00:00:02,000\\nSalut\\n' > t.srt; printf '<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"90\" height=\"90\"><circle cx=\"45\" cy=\"45\" r=\"40\" fill=\"red\"/></svg>' > x.svg; python3 -c \"import zipfile;z=zipfile.ZipFile('z.zip','w');z.write('n.md')\"; cp $(find /usr/share/fonts -name '*.ttf' 2>/dev/null | head -1) f.ttf")
for i,o in (('n.md','pdf'),('n.md','docx')): M.transforme(o,[T+'/'+i],T)
subprocess.run(['cp',T+'/n.pdf',T+'/b.pdf'])
ok=ko=0
for l in (['a.jpg'],['v.mp4'],['s.wav'],['n.pdf'],['n.pdf','b.pdf'],['n.md'],['n.docx'],['d.csv'],['j.json'],['t.srt'],['x.svg'],['z.zip'],['f.ttf'],['a.jpg','n.md']):
    for face in M.choix([M.ext(x) for x in l]):
        for p in face:
            if p['cle'] in('a:renomme','a:garde'): continue
            o=tempfile.mkdtemp(dir=T)
            try: r=M.transforme(p['cle'],[os.path.join(T,x) for x in l],o); ok+=1; print('ok ',l,p['cle'],[os.path.basename(x) for x in r][:3])
            except M.Souci as e: ko+=1; print('KO ',l,p['cle'],e)
print('FOXCYAN MyDrop :',ok,'bons',ko,'ratés')
sys.exit(ko > 2) # un PDF sans tableau ne peut pas devenir un tableur : deux refus attendus
