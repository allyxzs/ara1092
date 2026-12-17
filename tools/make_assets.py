#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real dark UI: cyan #35d3f4 accent, neighborhood tile map with
water/sewage bars, glass side cards, EN/PT/ES pills.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#35d3f4"
ACCENT2 = "#2dd4bf"

# (name, priority, water, sewage, loss) — same fictional demo data as core.go,
# ranked by priority score.
TILES = [
    ("Lagoa Seca", 53.7, 63, 29, 44, (248, 113, 113)),
    ("Porto Velho", 43.25, 74, 41, 38, (248, 113, 113)),
    ("Vila Ribeira", 30.0, 86, 58, 31, (251, 191, 36)),
    ("Serra Clara", 24.9, 88, 66, 27, (53, 211, 244)),
    ("Jardim Norte", 17.55, 92, 77, 22, (53, 211, 244)),
    ("Centro Alto", 5.8, 98, 94, 12, (45, 212, 191)),
]


def font(size, bold=False):
    path = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
            else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    if os.path.exists(path):
        return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (4, 20, 29))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(4 + 6 * y / H), int(20 + 16 * y / H), int(29 + 22 * y / H)))
    d.ellipse([-180, -220, 420, 320], fill=hx(ACCENT) + (50,))
    d.ellipse([820, 420, 1360, 900], fill=hx(ACCENT2) + (42,))
    # top bar pills
    d.rounded_rectangle([48, 36, 580, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA 1092 · Sanitation Atlas", font=font(26, True), fill=(230, 251, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(3, 34, 46) if i == 0 else (220, 245, 252))
    d.text((52, 118), "Neighborhood map · coverage and gaps", font=font(30, True), fill=(240, 252, 255))
    # hero panel: tile map 3x2
    d.rounded_rectangle([48, 180, 732, 690], 32, fill=(255, 255, 255, 14), outline=(255, 255, 255, 50), width=2)
    grow = 0.82 + 0.18 * t
    for i, (name, prio, water, sewage, loss, col) in enumerate(TILES):
        x = 76 + (i % 3) * 216
        y = 208 + (i // 3) * 232
        w, h = 196, 208
        d.rounded_rectangle([x, y, x + w, y + h], 22, fill=col + (95,), outline=col + (220,), width=3)
        if i == 0:  # selected tile pulses
            pad = int(4 + 3 * math.sin(t * math.pi * 2))
            d.rounded_rectangle([x - pad, y - pad, x + w + pad, y + h + pad], 26,
                                outline=hx(ACCENT) + (255,), width=4)
        d.text((x + 16, y + 14), name, font=font(19, True), fill=(255, 255, 255))
        d.text((x + 16, y + 44), f"{prio:.1f}", font=font(44, True), fill=(255, 255, 255))
        d.text((x + 118, y + 66), "priority", font=font(16), fill=(220, 245, 252))
        for j, (val, c) in enumerate([(water, hx(ACCENT)), (sewage, hx(ACCENT2))]):
            by = y + 118 + j * 30
            d.rounded_rectangle([x + 16, by, x + w - 16, by + 13], 7, fill=(255, 255, 255, 45))
            d.rounded_rectangle([x + 16, by, x + 16 + (w - 32) * val / 100 * grow, by + 13], 7, fill=c + (255,))
        d.text((x + 16, y + h - 30), f"water {water}% · sewage {sewage}% · loss {loss}%",
               font=font(14), fill=(225, 248, 255))
    # side cards
    cards = [("WATER COVERAGE", "87.4%"), ("SEWAGE COVERAGE", "68.1%"), ("MEAN LOSSES", "25.4%")]
    for i, (lab, val) in enumerate(cards):
        y = 180 + i * 132
        d.rounded_rectangle([764, y, 1152, y + 112], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
        d.text((794, y + 18), lab, font=font(19, True), fill=hx(ACCENT))
        d.text((794, y + 48), val, font=font(38, True), fill=(255, 255, 255))
    d.rounded_rectangle([764, 576, 1152, 690], 28, fill=(248, 113, 113, 40), outline=(248, 113, 113, 160), width=2)
    d.text((794, 592), "LARGEST GAP", font=font(19, True), fill=(254, 202, 202))
    d.text((794, 622), "Lagoa Seca", font=font(34, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
