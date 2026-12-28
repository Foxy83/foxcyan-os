import sys; sys.stdout.reconfigure(encoding="utf-8")
import subprocess,time,os,base64,urllib.request
def photo(n):
    subprocess.run(['powershell','-NoProfile','-Command',f"Add-Type -A System.Windows.Forms,System.Drawing;$b=[Windows.Forms.Screen]::PrimaryScreen.Bounds;$i=New-Object Drawing.Bitmap $b.Width,$b.Height;[Drawing.Graphics]::FromImage($i).CopyFromScreen(0,0,0,0,$i.Size);$i.Save('{n}.jpg',[Drawing.Imaging.ImageFormat]::Jpeg)"]); print('=PHOTO=',n+'.jpg'); print(base64.b64encode(open(n+'.jpg','rb').read()).decode())
subprocess.run('git fetch -q --depth 1 origin moteur-windows-editeur && git archive -o m.tar FETCH_HEAD && tar xf m.tar',shell=True); import glob; o=open('m.zip','wb'); [o.write(open(f,'rb').read()) for f in sorted(glob.glob('windows-editeur.zip.*'))]; o.close(); subprocess.run('mkdir m && tar xf m.zip -C m',shell=True); print(os.listdir('m'))
e=[os.path.abspath('m/'+x) for x in os.listdir('m') if x.endswith('.exe') and 'console' not in x][0]
print(subprocess.run([e.replace('.exe','.console.exe') ,'--version'],capture_output=True,text=True).stdout)
p=subprocess.Popen([e,'--project-manager','--rendering-method','gl_compatibility']); time.sleep(20); print('vivant',p.poll()); photo('pw1')
subprocess.run(['powershell','-NoProfile','-Command',"Add-Type -A System.Windows.Forms;[Windows.Forms.SendKeys]::SendWait('^n')"]); time.sleep(5); photo('pw2'); print('=FIN=')
