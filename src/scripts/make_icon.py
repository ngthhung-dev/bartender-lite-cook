"""Generate the Bartender Lite app icon (PNG, ICO, SVG).

Run from the src/ folder with Python + Pillow:
    python scripts/make_icon.py
"""
from PIL import Image, ImageDraw

BG = "#1D4ED8"      # blue background
TAG = "#FFFFFF"     # white label tag
INK = "#0F172A"     # barcode ink
ACCENT = "#F97316"  # orange hole ring

S = 1024  # master canvas


def tag_polygon(scale=1.0):
    # Label tag pointing left: notched end with a hole, body to the right.
    pts = [(250, 300), (820, 300), (820, 724), (250, 724), (130, 512)]
    return [(x * scale, y * scale) for x, y in pts]


BARS = [  # x, width (in master units) inside the tag body
    (380, 34), (432, 14), (464, 46), (528, 18), (564, 30),
    (612, 12), (642, 40), (700, 16), (734, 34),
]


def draw(size):
    k = size / S
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.rounded_rectangle((0, 0, S - 1, S - 1), radius=220, fill=BG)
    d.polygon(tag_polygon(), fill=TAG)
    # hole
    d.ellipse((222, 470, 306, 554), fill=ACCENT)
    d.ellipse((244, 492, 284, 532), fill=BG)
    if size >= 32:
        for x, w in BARS:
            d.rectangle((x, 380, x + w, 600), fill=INK)
        d.rectangle((380, 628, 768, 652), fill=INK)
    else:
        # small sizes: fewer, thicker bars so they stay readable
        for x, w in [(390, 60), (500, 40), (590, 70), (700, 50)]:
            d.rectangle((x, 380, x + w, 650), fill=INK)
    return im.resize((size, size), Image.LANCZOS) if size != S else im


def svg():
    poly = " ".join(f"{x:.0f},{y:.0f}" for x, y in tag_polygon(0.25))
    bars = "\n".join(
        f'    <rect x="{x/4:.1f}" y="95" width="{w/4:.1f}" height="55"/>' for x, w in BARS
    )
    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256" fill="none">
  <rect width="256" height="256" rx="55" fill="{BG}"/>
  <polygon points="{poly}" fill="{TAG}"/>
  <circle cx="66" cy="128" r="10.5" fill="{ACCENT}"/>
  <circle cx="66" cy="128" r="5" fill="{BG}"/>
  <g fill="{INK}">
{bars}
    <rect x="95" y="157" width="97" height="6"/>
  </g>
</svg>
'''


if __name__ == "__main__":
    big = draw(S)
    big.resize((512, 512), Image.LANCZOS).save("build/appicon.png")
    sizes = [16, 20, 24, 32, 40, 48, 64, 128, 256]
    imgs = [draw(s) for s in sizes]
    for path in ("build/windows/icon.ico", "build/windows/appicon.ico"):
        imgs[-1].save(path, format="ICO", sizes=[(s, s) for s in sizes], append_images=imgs[:-1])
    with open("frontend/src/assets/app-icon.svg", "w", encoding="utf-8") as f:
        f.write(svg())
    big.resize((256, 256), Image.LANCZOS).save("../docs/icon-preview.png")
    print("icons written")
