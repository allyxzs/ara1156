#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark premium dashboard, turquoise accent, theme
buoys (life rings) floating over layered SVG-style waves.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#2dd4bf"
ACCENT2 = "#22d3ee"


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else \
        "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


THEMES = [("SLEEP", 1, "#2dd4bf"), ("FOOD", 1, "#22d3ee"), ("PLAY", 1, "#5eead4"),
          ("SCHOOL", 1, "#38bdf8"), ("SAFETY", 1, "#fb7185"), ("EMOTIONS", 2, "#facc15")]


def wave(d, W, base, amp, phase, color):
    pts = [(x, base + amp * math.sin(x / 95.0 + phase)) for x in range(0, W + 1, 8)]
    d.polygon(pts + [(W, 750), (0, 750)], fill=color)


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (4, 24, 28))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(4 + 6 * y / H), int(24 + 18 * y / H), int(28 + 20 * y / H)))
    d.ellipse([-180, -220, 420, 320], fill=hx(ACCENT) + (50,))
    d.ellipse([840, 430, 1380, 920], fill=hx(ACCENT2) + (42,))
    # top bar pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA 1156 · Children's Guide", font=font(26, True), fill=(230, 251, 247))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(3, 37, 43) if i == 0 else (200, 245, 238))
    d.text((52, 118), "Buoys on the waves — one per theme", font=font(30, True), fill=(230, 251, 247))
    # sea panel with waves
    d.rounded_rectangle([48, 180, 1152, 560], 32, fill=(255, 255, 255, 14), outline=(255, 255, 255, 50), width=2)
    sea = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    sd = ImageDraw.Draw(sea)
    wave(sd, W, 470, 26, t * 6.28, (14, 116, 144, 140))
    wave(sd, W, 520, 22, 1.4 + t * 6.28, hx(ACCENT) + (96,))
    wave(sd, W, 565, 18, 2.8 + t * 6.28, (94, 234, 212, 76))
    mask = Image.new("L", (W, H), 0)
    ImageDraw.Draw(mask).rounded_rectangle([48, 180, 1152, 560], 32, fill=255)
    img.paste(Image.alpha_composite(img.convert("RGBA"), sea).convert("RGB"), (0, 0), mask)
    d = ImageDraw.Draw(img, "RGBA")
    # buoy cards bobbing on the waves
    for i, (lab, n, col) in enumerate(THEMES):
        x = 84 + i * 178
        bob = int(10 * math.sin(t * 6.28 + i * 1.1))
        y = 240 + bob
        d.rounded_rectangle([x, y, x + 156, y + 196], 24, fill=(255, 255, 255, 26),
                            outline=hx(col) + (230,), width=3)
        cx, cy, r = x + 78, y + 72, 44
        d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(236, 254, 255))
        d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=hx(col), width=20)
        d.text((cx - 8, cy - 20), str(n), font=font(36, True), fill=(6, 95, 91))
        tw = d.textlength(lab, font=font(19, True))
        d.text((x + (156 - tw) / 2, y + 140), lab, font=font(19, True), fill=(255, 255, 255))
    # KPI cards
    cards = [("QUESTIONS", "7"), ("URGENT (4-5)", "4"), ("TOP PRIORITY", "Safety")]
    for i, (lab, val) in enumerate(cards):
        x = 48 + i * 372
        d.rounded_rectangle([x, 592, x + 348, 704], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
        d.text((x + 30, 612), lab, font=font(19, True), fill=hx(ACCENT))
        d.text((x + 30, 642), val, font=font(38, True), fill=(255, 255, 255))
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
