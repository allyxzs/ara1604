#!/usr/bin/env python3
"""Generate print.png, demo.gif and logo.svg (PIL only, offline)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "assets")
ACC = "#818cf8"; NAME = 'Chemical Reaction Balancer'; HERO = "beam"; N = 1604
def rgb(h): return tuple(int(h[i:i+2], 16) for i in (1, 3, 5))
def font(sz, bold=False):
    for p in ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",):
        if os.path.exists(p): return ImageFont.truetype(p, sz)
    return ImageFont.load_default()
def scene(w, h, t=0.0):
    img = Image.new("RGB", (w, h), (7, 11, 18)); d = ImageDraw.Draw(img, "RGBA")
    a = rgb(ACC)
    for i in range(28):
        x = w * 0.85 - i * 14; d.ellipse([x-260, -300, x+260, 220], fill=a + (4,))
    d.rounded_rectangle([36, 34, 150, 92], 29, fill=a)
    d.text((58, 46), str(N), font=font(34, True), fill=(8, 16, 24))
    d.text((172, 40), NAME, font=font(30, True), fill=(232, 238, 247))
    d.text((174, 82), "ARA " + str(N) + " · local · EN/PT/ES", font=font(19), fill=(159, 178, 200))
    d.rounded_rectangle([36, 130, w-36, h-110], 26, fill=(255,255,255,14), outline=(255,255,255,44), width=2)
    cx, cy = w//2, (130+h-110)//2
    if HERO == "tiles":
        for r in range(3):
            for c in range(8):
                x, y = 90+c*((w-180)//8), cy-105+r*74
                on = (r*8+c) % 5 == int(t*10) % 5
                d.rounded_rectangle([x, y, x+86, y+62], 12, fill=a+(230,) if on else (255,255,255,26), outline=a+(160,))
                d.text((x+12, y+8), str(r*8+c+1), font=font(17, True), fill=(8,16,24) if on else (220,230,245))
    elif HERO == "strip":
        cols = [(239,68,68),(249,115,22),(245,197,66),(163,230,53),(52,211,153),(34,211,238),(96,165,250),(167,139,250)]
        for i, c in enumerate(cols):
            x = 80 + i*((w-160)//8)
            d.rounded_rectangle([x, cy-70, x+(w-160)//8-8, cy+70], 14, fill=c+(235,))
            d.text((x+16, cy+84), str(i*2), font=font(20, True), fill=(220,230,245))
        mx = 80 + (w-160) * (0.15 + 0.7*abs(math.sin(t*3.14)))
        d.polygon([(mx, cy-104), (mx-13, cy-80), (mx+13, cy-80)], fill=(255,255,255))
    elif HERO == "beam":
        ang = math.sin(t*6.28) * 0.10
        x1, y1 = cx-330, cy-40+math.sin(ang)*330; x2, y2 = cx+330, cy-40-math.sin(ang)*330
        d.line([x1, y1, x2, y2], fill=a+(255,), width=10)
        d.polygon([(cx, cy-40), (cx-44, cy+120), (cx+44, cy+120)], fill=(255,255,255,40), outline=a+(200,))
        for x, y, s in ((x1, y1, "2 H2 + O2"), (x2, y2, "2 H2O")):
            d.line([x, y, x, y+64], fill=(220,230,245), width=3)
            d.rounded_rectangle([x-92, y+64, x+92, y+118], 14, fill=(255,255,255,26), outline=a+(180,))
            d.text((x-72, y+80), s, font=font(21, True), fill=(232,238,247))
    elif HERO == "flask":
        d.line([cx, 170, cx, cy-60], fill=(220,230,245), width=8)
        dy = 170 + (t % 1.0) * (cy-240)
        d.ellipse([cx-11, dy, cx+11, dy+26], fill=a+(255,))
        d.polygon([(cx-40, cy-70), (cx+40, cy-70), (cx+150, cy+130), (cx-150, cy+130)], fill=(255,255,255,22), outline=a+(220,))
        d.polygon([(cx-105, cy+52), (cx+105, cy+52), (cx+150, cy+130), (cx-150, cy+130)], fill=a+(190,))
    elif HERO == "molecule":
        pts = [(cx, cy), (cx-190, cy-80), (cx+190, cy-80), (cx-150, cy+105), (cx+150, cy+105)]
        for p in pts[1:]: d.line([pts[0], p], fill=(220,230,245), width=9)
        for i, (x, y) in enumerate(pts):
            r = 58 if i == 0 else 40 + 6*math.sin(t*6.28+i)
            d.ellipse([x-r, y-r, x+r, y+r], fill=a+(255,) if i == 0 else (255,255,255,235))
            d.text((x-11, y-15), "C" if i == 0 else "H", font=font(30, True), fill=(8,16,24))
    else:  # bench
        for i in range(5):
            x = 90 + i*((w-180)//5)
            d.rounded_rectangle([x, cy-110, x+(w-180)//5-18, cy+110], 18, fill=(255,255,255,22), outline=a+(150,))
            d.ellipse([x+34, cy-78, x+94, cy-18], outline=a+(255,), width=6)
            for j in range(3):
                bw = 60 + 90*abs(math.sin(t*3.14 + i + j))
                d.rounded_rectangle([x+26, cy+6+j*34, x+26+bw, cy+24+j*34], 9, fill=a+(210,))
    for i, lab in enumerate(("EN", "PT", "ES")):
        x = w-270+i*78
        d.rounded_rectangle([x, h-84, x+64, h-40], 22, fill=a if i == int(t*3) % 3 else (255,255,255,26))
        d.text((x+17, h-74), lab, font=font(19, True), fill=(8,16,24) if i == int(t*3) % 3 else (220,230,245))
    return img
def main():
    os.makedirs(ROOT, exist_ok=True)
    scene(1200, 675).save(os.path.join(ROOT, "print.png"))
    frames = [scene(720, 405, i/12) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    logo = ('<svg xmlns="http://www.w3.org/2000/svg" width="128" height="128" viewBox="0 0 128 128">'
            '<rect width="128" height="128" rx="28" fill="#0a101c"/>'
            f'<circle cx="64" cy="52" r="26" fill="none" stroke="{ACC}" stroke-width="7"/>'
            f'<rect x="26" y="92" width="76" height="10" rx="5" fill="{ACC}"/></svg>\n')
    open(os.path.join(ROOT, "logo.svg"), "w").write(logo)
    print("assets ok")
if __name__ == "__main__": main()
