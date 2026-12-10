"""Cleans the drawn icon and scales it to icon.png.

Usage: python3 icon.py <drawn> <clean> <icon>. It needs Pillow and NumPy.

The drawing came on a white background. The white that reaches the border
becomes transparent, and the edge pixels that blend it with the navy
outline keep the outline's color with a partial alpha. White inside an
outline, such as the eyes and the lens, stays. <clean> is the full-size
result, which social-preview.py reads.
"""
import sys

import numpy as np
from PIL import Image, ImageDraw, ImageFilter

drawn, clean_path, icon_path = sys.argv[1:4]
src = Image.open(drawn).convert("RGB")
a = np.asarray(src).astype(float)
h, w = a.shape[:2]

# The background: near-white pixels connected to the border.
light = Image.fromarray(((a.min(axis=2) > 225) * 255).astype(np.uint8))
pad = Image.new("L", (w + 2, h + 2), 255)
pad.paste(light, (1, 1))
ImageDraw.floodfill(pad, (0, 0), 128)
background = np.asarray(pad)[1:-1, 1:-1] == 128

# The edge: two pixels of the drawing next to the background. Their alpha
# is how dark they are, against the outline's navy.
near = np.asarray(Image.fromarray((background * 255).astype(np.uint8)).filter(ImageFilter.MaxFilter(5))) > 0
edge = near & ~background
navy = np.array([16, 28, 58], dtype=float)
lum = a.mean(axis=2)
edge_alpha = np.clip((255 - lum) / (255 - navy.mean()), 0, 1)

out = np.zeros((h, w, 4))
out[..., :3] = a
out[..., 3] = 255
out[background, 3] = 0
out[edge, 3] = edge_alpha[edge] * 255
out[edge, :3] = navy
img = Image.fromarray(out.clip(0, 255).astype(np.uint8))

# Center what is left on a square canvas, with a small margin.
box = img.getbbox()
side = int(max(box[2] - box[0], box[3] - box[1]) * 1.04)
clean = Image.new("RGBA", (side, side), (0, 0, 0, 0))
clean.alpha_composite(img.crop(box), ((side - (box[2] - box[0])) // 2, (side - (box[3] - box[1])) // 2))
clean.save(clean_path)

icon = clean.resize((512, 512), Image.LANCZOS)
icon.quantize(256, method=Image.Quantize.FASTOCTREE, dither=Image.Dither.NONE).save(icon_path, optimize=True)
