#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 944 com PIL.

Desenha o laboratório forense: bancada escura, mesa de luz acesa com três
fotos marcadas de caneta vermelha, prancheta de evidências e o carimbo da
ressalva. O GIF mostra as marcações numeradas aparecendo uma a uma sobre a
foto com artefatos, enquanto o escore sobe na prancheta.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(RAIZ, "assets")

FUNDO = (16, 21, 18)
BANCADA = (23, 33, 29)
MESA = (232, 240, 216)
MESA_BORDA = (51, 71, 58)
PAPEL = (253, 251, 244)
RETRATO_FUNDO = (43, 58, 66)
PELE = (217, 180, 143)
VERMELHO = (209, 75, 63)
VERMELHO_ESCURO = (163, 51, 39)
CREME = (244, 234, 210)
VERDE_CLARO = (185, 199, 180)
LATAO = (201, 164, 92)
MADEIRA = (107, 74, 44)
FICHA = (247, 242, 223)
TINTA = (46, 51, 42)


def fonte(tamanho, negrito=False):
    candidatos = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
    ]
    for caminho in candidatos:
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def desenhar_retrato(d, x, y, larg, alt, sombra_luz, olho_dir_alt):
    """Retrato procedural abstrato: rosto oval, metade sombreada, olhos."""
    d.rectangle([x, y, x + larg, y + alt], fill=RETRATO_FUNDO)
    cx, cy = x + larg // 2, y + alt // 2 + 6
    rx, ry = int(larg * 0.27), int(alt * 0.35)
    d.ellipse([cx - rx, cy - ry, cx + rx, cy + ry], fill=PELE)
    # Metade direita sombreada (assimetria de luz).
    d.pieslice([cx - rx, cy - ry, cx + rx, cy + ry], start=-90, end=90,
               fill=tuple(int(c * (1 - sombra_luz)) for c in PELE))
    # Cabelo.
    d.pieslice([cx - rx - 4, cy - ry - 10, cx + rx + 4, cy - ry + int(ry * 0.9)],
               start=180, end=360, fill=(58, 46, 38))
    # Olhos.
    for dx, alt_olho in ((-int(rx * 0.42), 7), (int(rx * 0.42), olho_dir_alt)):
        d.ellipse([cx + dx - 9, cy - 12 - alt_olho, cx + dx + 9, cy - 12 + alt_olho],
                   fill=(255, 255, 255))
        d.ellipse([cx + dx - 3, cy - 15, cx + dx + 3, cy - 9], fill=(38, 48, 58))
    # Nariz e boca.
    d.line([cx, cy, cx - 4, cy + int(ry * 0.32)], fill=(185, 141, 99), width=3)
    d.arc([cx - int(rx * 0.42), cy + int(ry * 0.3), cx + int(rx * 0.42), cy + int(ry * 0.72)],
          start=15, end=165, fill=(156, 90, 74), width=4)


def desenhar_foto(img, x, y, larg, rotulo, escore, cor_escore, sombra, olho_dir,
                  marcacoes):
    d = ImageDraw.Draw(img)
    alt_retrato = int(larg * 0.92)
    alt_total = alt_retrato + 64
    d.rectangle([x + 5, y + 7, x + larg + 5, y + alt_total + 7], fill=(150, 170, 140))
    d.rectangle([x, y, x + larg, y + alt_total], fill=PAPEL)
    # Fita adesiva no topo.
    d.rectangle([x + larg // 2 - 42, y - 12, x + larg // 2 + 42, y + 10],
                fill=(232, 217, 160))
    desenhar_retrato(d, x + 10, y + 10, larg - 20, alt_retrato - 10, sombra, olho_dir)
    # Marcações de caneta vermelha numeradas.
    posicoes = [(0.18, 0.16), (0.78, 0.2), (0.5, 0.62),
                (0.14, 0.78), (0.82, 0.8), (0.52, 0.34)]
    for numero in marcacoes:
        px, py = posicoes[numero - 1]
        mx, my = x + int(larg * px), y + int(alt_retrato * py)
        d.ellipse([mx - 16, my - 16, mx + 16, my + 16], outline=VERMELHO, width=4)
        d.text((mx, my), str(numero), font=fonte(19, True), fill=VERMELHO_ESCURO,
               anchor="mm")
    d.text((x + 12, y + alt_retrato + 8), rotulo, font=fonte(15), fill=(58, 68, 56))
    d.text((x + 12, y + alt_retrato + 32), f"{escore:.1f}/100", font=fonte(24, True),
           fill=cor_escore)
    return alt_total


def cena(larg, alt, marcacoes_artefato, escore_artefato, lupa_x=None):
    img = Image.new("RGB", (larg, alt), FUNDO)
    d = ImageDraw.Draw(img)
    escala = larg / 1200
    # Placa do laboratório.
    d.rounded_rectangle([40, 26, larg - 40, 108], radius=10, fill=BANCADA,
                        outline=(90, 107, 96), width=2)
    d.text((larg // 2, 56), "LABORATÓRIO FORENSE · ARA 944", font=fonte(30, True),
           fill=CREME, anchor="mm")
    d.text((larg // 2, 88), "detecção de deepfakes com evidências — sinal não é veredito",
           font=fonte(17), fill=VERDE_CLARO, anchor="mm")
    # Mesa de luz.
    mesa = [40, 132, int(larg * 0.68), alt - 92]
    d.rounded_rectangle(mesa, radius=14, fill=MESA, outline=MESA_BORDA, width=12)
    d.text((mesa[0] + 22, mesa[1] + 18), "MESA DE LUZ · 9440", font=fonte(15, True),
           fill=(90, 107, 96))
    # Régua na base da mesa.
    for i in range(28):
        rx = mesa[0] + 24 + i * int(26 * escala)
        d.line([rx, mesa[3] - 16, rx, mesa[3] - 4], fill=(143, 167, 147), width=2)
    larg_foto = int(218 * escala)
    y_foto = mesa[1] + int(58 * escala)
    xs = [mesa[0] + int(34 * escala), mesa[0] + int(282 * escala),
          mesa[0] + int(530 * escala)]
    desenhar_foto(img, xs[0], y_foto, larg_foto, "B · depoimento viral",
                  escore_artefato, VERMELHO_ESCURO, 0.42, 3, marcacoes_artefato)
    desenhar_foto(img, xs[1], y_foto + 14, larg_foto, "C · foto de rua",
                  20.8, (201, 147, 10), 0.18, 6, [5, 6])
    desenhar_foto(img, xs[2], y_foto, larg_foto, "A · entrevista estúdio",
                  0.0, (63, 125, 78), 0.08, 7, [])
    # Lupa sobre a foto com artefatos (só no GIF).
    if lupa_x is not None:
        d = ImageDraw.Draw(img)
        lx = xs[0] + int(lupa_x * larg_foto)
        ly = y_foto + int(larg_foto * 0.45)
        d.ellipse([lx - 52, ly - 52, lx + 52, ly + 52], outline=LATAO, width=9)
        d.line([lx + 38, ly + 38, lx + 82, ly + 84], fill=LATAO, width=15)
    # Anotações e saquinhos de evidência sobre a mesa.
    d = ImageDraw.Draw(img)
    ny = mesa[3] - int(150 * escala) - 40
    for i, texto in enumerate(["lacre 944-B: luz cintila", "olho dir. não fecha",
                               "conferir procedência"]):
        nx = mesa[0] + int(40 * escala) + i * int(196 * escala)
        d.rectangle([nx, ny, nx + int(180 * escala), ny + 62], fill=(247, 242, 223),
                    outline=(180, 170, 140))
        d.rectangle([nx, ny, nx + int(180 * escala), ny + 16], fill=(232, 217, 160))
        d.text((nx + 12, ny + 38), texto, font=fonte(15), fill=TINTA, anchor="lm")
    # Carimbo da ressalva.
    carimbo = Image.new("RGBA", (430, 64), (0, 0, 0, 0))
    dc = ImageDraw.Draw(carimbo)
    dc.rounded_rectangle([3, 3, 427, 61], radius=8, outline=VERMELHO_ESCURO + (255,),
                         width=5)
    dc.text((215, 32), "NÃO PROVA AUTENTICIDADE", font=fonte(27, True),
            fill=VERMELHO_ESCURO + (255,), anchor="mm")
    carimbo = carimbo.rotate(8, expand=True, resample=Image.BICUBIC)
    img.paste(carimbo, (mesa[2] - 450, mesa[3] - 118), carimbo)
    # Prancheta de evidências.
    px0, py0, px1, py1 = int(larg * 0.71), 132, larg - 40, alt - 92
    d.rounded_rectangle([px0, py0 + 16, px1, py1], radius=12, fill=MADEIRA)
    d.rounded_rectangle([(px0 + px1) // 2 - 62, py0, (px0 + px1) // 2 + 62, py0 + 34],
                        radius=8, fill=(160, 166, 172))
    d.rectangle([px0 + 16, py0 + 46, px1 - 16, py1 - 16], fill=FICHA)
    tx = px0 + 34
    ty = py0 + 66
    d.text((tx, ty), "Ficha de evidências", font=fonte(23, True), fill=TINTA)
    ty += 38
    d.text((tx, ty), "B · depoimento viral", font=fonte(17), fill=TINTA)
    ty += 30
    d.text((tx, ty), f"escore {escore_artefato:.1f}/100", font=fonte(21, True),
           fill=VERMELHO_ESCURO)
    evidencias = [
        ("Luz inconsistente", 75.6), ("Bordas instáveis", 60.7),
        ("Padrão de piscar", 94.0), ("Ruído irregular", 64.1),
        ("Blocos de compressão", 52.5), ("Procedência", 99.0),
    ]
    ty += 44
    for i, (rotulo, sub) in enumerate(evidencias, start=1):
        visivel = i in marcacoes_artefato
        cor = VERMELHO_ESCURO if visivel else (170, 165, 145)
        d.ellipse([tx, ty, tx + 24, ty + 24], outline=cor, width=3)
        d.text((tx + 12, ty + 12), str(i), font=fonte(15, True), fill=cor, anchor="mm")
        d.text((tx + 34, ty + 2), rotulo, font=fonte(16), fill=TINTA if visivel else cor)
        barra_larg = px1 - tx - 130
        d.rounded_rectangle([tx + 34, ty + 26, tx + 34 + barra_larg, ty + 36],
                            radius=5, fill=(221, 211, 180))
        if visivel:
            d.rounded_rectangle(
                [tx + 34, ty + 26, tx + 34 + int(barra_larg * sub / 100), ty + 36],
                radius=5, fill=VERMELHO if sub >= 60 else (201, 147, 10))
            d.text((tx + 42 + barra_larg, ty + 20), f"{sub:.0f}", font=fonte(15),
                   fill=TINTA)
        ty += 52
    d.text((tx, py1 - 52), "sinal ≠ veredito", font=fonte(16, True),
           fill=VERMELHO_ESCURO)
    # Rodapé.
    d.text((larg // 2, alt - 52),
           "bancada local em 127.0.0.1:9440 · mídia procedural de brinquedo · nenhuma rede",
           font=fonte(16), fill=(143, 167, 147), anchor="mm")
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    print_img = cena(1200, 760, [1, 2, 3, 4, 5, 6], 73.8)
    print_img.save(os.path.join(ASSETS, "print.png"))

    quadros = []
    total = 24
    for i in range(total):
        # Marcações aparecem uma a uma; o escore sobe junto; a lupa varre.
        n_marcas = min(6, 1 + i // 3) if i > 1 else 0
        marcacoes = list(range(1, n_marcas + 1))
        escore = 73.8 * min(1.0, i / 18)
        lupa = 0.15 + 0.7 * (0.5 - 0.5 * math.cos(i / (total - 1) * math.pi))
        quadros.append(cena(900, 570, marcacoes, escore, lupa_x=lupa))
    quadros[0].save(
        os.path.join(ASSETS, "demo.gif"), save_all=True,
        append_images=quadros[1:], duration=140, loop=0, optimize=True,
    )
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()
