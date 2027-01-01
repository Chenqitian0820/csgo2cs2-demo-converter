"""Generate the original, minimal converter icon in all Windows icon sizes."""
from pathlib import Path
import shutil
from PIL import Image, ImageDraw

def main():
    k=4; size=256
    im=Image.new("RGBA",(size*k,size*k),(0,0,0,0))
    d=ImageDraw.Draw(im)
    def coords(seq): return tuple(round(v*k) for v in seq)
    # Single ink-blue rounded square, with a single white conversion arrow.
    d.rounded_rectangle(coords((9,9,247,247)),radius=54*k,fill="#252e43")
    # The path is a right-facing arrow with a small play-like terminal.
    # Muted blue entry stroke and ivory arrow remain legible at 16px.
    d.rounded_rectangle(coords((52,106,101,150)),radius=22*k,fill="#8aabfa")
    d.rounded_rectangle(coords((83,116,181,140)),radius=12*k,fill="#ffffff")
    d.line([coords((151,87)),coords((192,128)),coords((151,169))],fill="#ffffff",width=24*k,joint="curve")
    for x,y in [(151,87),(192,128),(151,169)]:
        d.ellipse(coords((x-12,y-12,x+12,y+12)),fill="#ffffff")
    out=im.resize((size,size),Image.Resampling.LANCZOS)
    path=Path(__file__).resolve().parents[2]/"bin"/"csgo2cs2.ico"
    out.save(path,format="ICO",sizes=[(16,16),(24,24),(32,32),(48,48),(64,64),(128,128),(256,256)])
    out.save(path.with_suffix(".png"))
    web=Path(__file__).resolve().parents[1]/"compactgui"/"web"
    if web.exists():
        shutil.copyfile(path,web/"favicon.ico")
        shutil.copyfile(path.with_suffix(".png"),web/"icon.png")
    print(path)
if __name__=="__main__":main()
