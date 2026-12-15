#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): álbum de bebê com
varal de roupinhas, polaroids com fita adesiva e os dados reais da demo.
O GIF balança as roupinhas do varal e enche a barra do enxoval."""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
MARROM = (122, 74, 43)
SUAVE = (154, 122, 92)


def fonte(tam, bold=False):
    try:
        return ImageFont.truetype(SERIF_B if bold else SERIF, tam)
    except OSError:
        return ImageFont.load_default()


def roupinha(d, cx, topo, cor, angulo):
    """Body pendurado por dois prendedores, balançando em torno do varal."""
    dx = int(math.sin(angulo) * 14)
    # prendedores
    for px in (cx - 22, cx + 14):
        d.rounded_rectangle([px, topo, px + 8, topo + 20], 3, fill=(217, 164, 65),
                            outline=(185, 141, 95))
    y = topo + 18
    corpo = [(cx - 34 + dx, y + 8), (cx + dx, y - 2), (cx + 34 + dx, y + 8),
             (cx + 46 + dx, y + 34), (cx + 26 + dx, y + 42), (cx + 26 + dx, y + 78),
             (cx + dx, y + 88), (cx - 26 + dx, y + 78), (cx - 26 + dx, y + 42),
             (cx - 46 + dx, y + 34)]
    d.polygon(corpo, fill=cor)
    d.ellipse([cx - 11 + dx, y + 30, cx + 11 + dx, y + 52], fill=(255, 250, 240))


def polaroid(img, x, y, rotulo, numero, detalhe, cor_fita, angulo):
    cartao = Image.new("RGBA", (212, 172), (0, 0, 0, 0))
    d = ImageDraw.Draw(cartao)
    d.rectangle([6, 14, 206, 166], fill=(255, 255, 255))
    d.rectangle([18, 26, 194, 114], fill=(253, 246, 236), outline=(240, 226, 204))
    d.text((106, 56), numero, font=fonte(30 if len(numero) <= 7 else 24, True), fill=MARROM, anchor="mm")
    d.text((106, 92), detalhe, font=fonte(13), fill=SUAVE, anchor="mm")
    d.text((106, 140), rotulo, font=fonte(15), fill=MARROM, anchor="mm")
    d.rectangle([62, 2, 150, 28], fill=cor_fita + (215,))
    cartao = cartao.rotate(angulo, expand=True, resample=Image.BICUBIC)
    img.paste(cartao, (x, y), cartao)


def cena(t):
    """t em 0..1: progresso da animação (balanço + barra do enxoval)."""
    img = Image.new("RGB", (W, H), (247, 232, 210))
    d = ImageDraw.Draw(img)
    for x in range(17, W, 34):
        for y in range(17, H, 34):
            d.ellipse([x - 3, y - 3, x + 3, y + 3], fill=(238, 217, 184))
    # varal curvo com roupinhas
    pontos = [(x, 26 + int(46 * math.sin(math.pi * x / W))) for x in range(0, W + 1, 20)]
    d.line(pontos, fill=(185, 141, 95), width=3)
    cores = [(127, 176, 105), (238, 180, 192), (122, 165, 196), (224, 180, 88), (217, 123, 143)]
    for i, cx in enumerate((110, 270, 430, 590, 730)):
        topo = 26 + int(46 * math.sin(math.pi * cx / W)) - 4
        roupinha(d, cx, topo, cores[i], math.sin(t * math.pi * 2 + i) * 0.9)
    # álbum
    d.rounded_rectangle([56, 158, 764, 434], 16, fill=(255, 250, 240))
    for cy in range(190, 420, 44):
        d.ellipse([70, cy - 8, 86, cy + 8], fill=(247, 232, 210), outline=(201, 160, 107))
    d.text((104, 176), "Álbum do bebê", font=fonte(30, True), fill=MARROM)
    d.text((104, 214), "ARA 509 · Maternidade & Bebês · dados fictícios da demo",
           font=fonte(15), fill=SUAVE)
    polaroid(img, 100, 238, "contando as semanas", "23 sem. + 0 d",
             "DPP estimada 2027-04-13", (168, 198, 134), 1.6)
    polaroid(img, 322, 238, "o enxoval no varal", "66,7%",
             "8 de 12 itens prontos", (238, 180, 192), -1.2)
    polaroid(img, 544, 238, "mamadas & soninhos", "6 mamadas",
             "sono 7h20 em 4 trechos", (169, 198, 222), 0.9)
    d = ImageDraw.Draw(img)
    # barra do enxoval enchendo
    d.rounded_rectangle([104, 446 - 34, 716, 446 - 20], 7, fill=(240, 226, 204))
    largura = int(612 * 0.667 * t)
    if largura > 8:
        d.rounded_rectangle([104, 412, 104 + largura, 426], 7, fill=(224, 138, 90))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    cena(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    quadros = [cena(i / 11) for i in range(12)]
    quadros[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets gerados: print.png, demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
