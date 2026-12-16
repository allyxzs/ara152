
#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (PIL) refletindo a UI escura."""
import math
import os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
BG, CARD, AMBAR, CLARO, SUAVE = (16, 14, 10), (34, 30, 22), (245, 185, 66), (243, 234, 216), (207, 192, 164)
FB = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"
FR = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"


def fonte(tam, bold=False):
    return ImageFont.truetype(FB if bold else FR, tam)


def esfera(d, cx, cy, r, angulo=45, elevacao=35):
    rad = math.radians(angulo)
    comp = min(320, 90 + (1 / math.tan(math.radians(elevacao))) * 70)
    sx = cx - math.cos(rad) * (1 / math.tan(math.radians(elevacao))) * 55
    d.ellipse([sx - comp, cy + r - 14, sx + comp, cy + r + 38], fill=(0, 0, 0))
    # sombreamento por círculos concêntricos deslocados na direção da luz
    alcance = 0.35 + 0.5 * (1 - elevacao / 90)
    hx, hy = cx + math.cos(rad) * alcance * r, cy - math.sin(rad) * alcance * r
    passos = 46
    for i in range(passos, 0, -1):
        t = i / passos
        px, py = cx + (hx - cx) * (1 - t), cy + (hy - cy) * (1 - t)
        rr = r * t
        v = int(36 + (1 - t) * 200)
        cor = (min(255, int(v * 1.05)), int(v * 0.93), int(v * 0.72))
        d.ellipse([px - rr, py - rr, px + rr, py + rr], fill=cor)
    sol = (cx + math.cos(rad) * (r + 78), cy - math.sin(rad) * (r + 52))
    d.ellipse([sol[0] - 30, sol[1] - 30, sol[0] + 30, sol[1] + 30], outline=(245, 185, 66, 90), width=3)
    d.ellipse([sol[0] - 18, sol[1] - 18, sol[0] + 18, sol[1] + 18], fill=AMBAR)


def cena(angulo=45, elevacao=35):
    img = Image.new("RGB", (1280, 800), BG)
    d = ImageDraw.Draw(img, "RGBA")
    for r in range(420, 0, -30):
        d.ellipse([1280 - r, -r // 2, 1280 + r, r], fill=(245, 185, 66, 7))
    d.text((48, 36), "ARA 152 · Desenho Essencial", font=fonte(30, True), fill=CLARO)
    for i, pill in enumerate(["Luz & sombra", "Exercícios", "API"]):
        x = 760 + i * 160
        d.rounded_rectangle([x, 32, x + 148, 76], 22, fill=AMBAR if i == 0 else (42, 36, 24))
        d.text((x + 16, 43), pill, font=fonte(16, i == 0), fill=(36, 26, 2) if i == 0 else CLARO)
    d.rounded_rectangle([48, 104, 760, 752], 30, fill=CARD, outline=(255, 255, 255, 36))
    d.text((84, 132), "Veja a luz antes", font=fonte(42, True), fill=CLARO)
    d.text((84, 184), "de desenhar.", font=fonte(42, True), fill=AMBAR)
    esfera(d, 380, 460, 150, angulo, elevacao)
    tons = [242, 186, 130, 74, 18]
    for i, v in enumerate(tons):
        x = 96 + i * 124
        d.rounded_rectangle([x, 664, x + 112, 724], 12, fill=(v, v, v))
        d.text((x + 48, 696), str(i + 1), font=fonte(16, True),
               fill=(36, 26, 2) if i < 3 else CLARO)
    d.rounded_rectangle([784, 104, 1232, 752], 30, fill=CARD, outline=(255, 255, 255, 36))
    d.text((820, 132), "Posição da luz", font=fonte(28, True), fill=CLARO)
    for i, (rot, val, frac) in enumerate([("Direção da luz", f"{angulo}°", angulo / 360),
                                          ("Elevação", f"{elevacao}°", elevacao / 85)]):
        y = 196 + i * 110
        d.text((820, y), rot, font=fonte(17), fill=SUAVE)
        d.text((1130, y - 6), val, font=fonte(24, True), fill=AMBAR)
        d.rounded_rectangle([820, y + 44, 1196, y + 56], 6, fill=(255, 255, 255, 40))
        d.rounded_rectangle([820, y + 44, 820 + int(376 * frac), y + 56], 6, fill=AMBAR)
        cx = 820 + int(376 * frac)
        d.ellipse([cx - 13, y + 37, cx + 13, y + 63], fill=AMBAR)
    raios = 1 / math.tan(math.radians(elevacao))
    d.text((820, 440), f"{raios:.2f}".replace(".", ","), font=fonte(72, True), fill=(255, 255, 255))
    d.text((820, 528), "raios de sombra projetada", font=fonte(18), fill=SUAVE)
    d.rounded_rectangle([820, 584, 1196, 716], 18, fill=(245, 185, 66, 28))
    d.text((844, 604), "Plano de 30 min · iniciante", font=fonte(19, True), fill=(255, 210, 122))
    d.text((844, 640), "esfera · cubo · cilindro · cone", font=fonte(17), fill=SUAVE)
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena().save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(angulo=20 + i * 16, elevacao=18 + i * 6).resize((960, 600)) for i in range(9)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=460, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()
