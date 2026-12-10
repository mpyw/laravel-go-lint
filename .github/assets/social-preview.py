"""Draws social-preview.png for laravel-go-lint from the icon.

Usage: python3 social-preview.py <icon> <out>. It needs Pillow, and the SF
fonts that macOS ships in /System/Library/Fonts.
"""
import sys

from PIL import Image, ImageDraw, ImageFilter, ImageFont

icon_path, out_path = sys.argv[1], sys.argv[2]
W, H = 1280, 640
BG = (28, 24, 38)
NAME = "laravel-go-lint"
TAGLINE = ["Catch what Laravel for Go panics on,", "before the code runs"]

img = Image.new("RGBA", (W, H), BG + (255,))

# The icon on the right, with a soft glow behind it.
size = 500
icon = Image.open(icon_path).convert("RGBA").resize((size, size), Image.LANCZOS)
ix, iy = W - 60 - size, (H - size) // 2
glow = Image.new("RGBA", (W, H), (0, 0, 0, 0))
ImageDraw.Draw(glow).ellipse((ix + 10, iy + 10, ix + size - 10, iy + size - 10), fill=(255, 70, 50, 70))
img.alpha_composite(glow.filter(ImageFilter.GaussianBlur(60)))
img.alpha_composite(icon, (ix, iy))

# The name and the tagline on the left, left-aligned.
def rounded(px, weight):
    f = ImageFont.truetype("/System/Library/Fonts/SFNSRounded.ttf", px)
    f.set_variation_by_name(weight)
    return f

d = ImageDraw.Draw(img)
title, tag = rounded(84, "Bold"), rounded(36, "Semibold")
tx = 90
tb = d.textbbox((0, 0), NAME, font=title)
lines = [d.textbbox((0, 0), line, font=tag) for line in TAGLINE]
line_h = max(b[3] - b[1] for b in lines)
gap, spacing = 30, 14
block = (tb[3] - tb[1]) + gap + len(TAGLINE) * line_h + (len(TAGLINE) - 1) * spacing
top = (H - block) // 2
d.text((tx - tb[0], top - tb[1]), NAME, font=title, fill=(255, 255, 255))
y = top + (tb[3] - tb[1]) + gap
for line, b in zip(TAGLINE, lines):
    d.text((tx - b[0], y - b[1]), line, font=tag, fill=(255, 176, 166))
    y += line_h + spacing

img.convert("RGB").quantize(256, method=Image.Quantize.MEDIANCUT, dither=Image.Dither.NONE).save(out_path, optimize=True)
