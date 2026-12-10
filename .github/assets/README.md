# Assets

| File | Size | Used by |
| --- | --- | --- |
| `icon.png` | 512×512, transparent | The top of the README, and the docs site's logo and favicon |
| `social-preview.png` | 1280×640 | The repository's social preview, set in its settings, and the docs site's link preview card |

The icon was drawn with ChatGPT from the prompts below. `icon.py` made its white background transparent and scaled it. `social-preview.py` drew the preview from the cleaned icon. Both scripts need Pillow, and `icon.py` needs NumPy too. `social-preview.py` reads the SF fonts that macOS ships.

```bash
python3 icon.py drawn.png clean.png icon.png
python3 social-preview.py clean.png social-preview.png
```

The images are reduced to 256 colors, as the scripts save them.

## Logo

The first prompt:

```text
A flat vector logo for an open-source developer tool.
A cute Go gopher mascot (light blue #00ADD8, round body, big
round eyes, small buck teeth, tan hands and feet) casually leans
its arm on a small staircase of three red isometric cubes
(flat red #FF2D20), like resting on a step. The red cubes must
NOT resemble the Laravel logo: no L shape, no folded-ribbon shape,
just simple stacked cubes.
The gopher holds a small magnifying glass in its other hand,
looking relaxed and curious, as if inspecting code.
Style: minimal flat vector, thick dark navy outlines, no
gradients, no shadows, no text. Limited palette: red, gopher
blue, tan, white, dark navy.
Square composition with even margins on all sides, the gopher
and cubes centered together. Plain white background.
It must still read clearly at 32px as a GitHub avatar.
```

Then, on the drawing it gave:

```text
Edit this image. Keep the gopher exactly the same: pose, face,
magnifying glass, colors, line style.
Redraw only the red staircase so it is clearly built from six
separate, identical isometric cubes: one column of 1 cube,
one column of 2 cubes, one column of 3 cubes.
Outline every cube on its own with the same thick dark navy line,
so a line runs along every edge where two cubes touch, both
between stacked cubes and between neighboring columns.
Every visible face of every cube (top, left, right) is outlined
separately. No merged faces, no missing edges.
Keep the flat red fill (#FF2D20), no shading, no gradients.
Keep the white background, with no text.
```

The red cubes stand for Laravel without being its logo, which is Laravel Holdings Inc.'s trademark. The Go gopher was designed by Renée French, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
