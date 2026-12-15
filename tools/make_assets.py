#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) com PIL.

Cena: gravador cassete de mesa tocando a fita da demo ("Fechar o
relatório da manhã", 9 passos, 9 ok, 4330ms simulados). Os carretéis
giram e o contador avança no GIF; a lista de faixas acende passo a
passo.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 820, 460

FUNDO = (36, 29, 24)
PLASTICO = (74, 59, 48)
PLASTICO_ESCURO = (51, 41, 31)
FITA = (58, 47, 40)
PRETO = (23, 18, 16)
ETIQUETA = (242, 228, 196)
VERMELHO = (179, 64, 46)
VERDE = (46, 107, 52)
CREME = (255, 243, 224)
TINTA = (51, 41, 29)
MARROM = (109, 92, 67)
AREIA = (160, 139, 109)

# (id, ação, duração ms) — placar real da demo
FAIXAS = [
    ("abrir-sistema", "abrir", 800),
    ("digitar-usuario", "digitar", 860),
    ("digitar-senha", "digitar", 820),
    ("clicar-entrar", "clicar", 250),
    ("esperar-carregar", "esperar", 600),
    ("selecionar-mes", "selecionar", 350),
    ("conferir-total", "conferir", 180),
    ("extrair-protocolo", "extrair", 220),
    ("exportar-pdf", "clicar", 250),
]


def fonte(tamanho, negrito=False):
    nomes = ["DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf",
             "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"]
    for nome in nomes:
        caminho = "/usr/share/fonts/truetype/dejavu/" + nome
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def carretel(dr, cx, cy, raio, angulo):
    dr.ellipse([cx - raio, cy - raio, cx + raio, cy + raio], fill=PRETO)
    for i in range(6):
        a = math.radians(angulo + i * 60)
        x1, y1 = cx + (raio - 6) * math.sin(a), cy - (raio - 6) * math.cos(a)
        dr.line([(cx, cy), (x1, y1)], fill=ETIQUETA, width=11)
    dr.ellipse([cx - 14, cy - 14, cx + 14, cy + 14], fill=VERMELHO)


def cena(t):
    """t em 0..1: progresso da fita (carretéis, contador, faixas)."""
    img = Image.new("RGB", (L, A), FUNDO)
    dr = ImageDraw.Draw(img)
    dr.text((28, 16), "ARA 684 — Gravador de Fluxos", font=fonte(27, True), fill=(232, 220, 192))
    dr.text((28, 52), "ações gravadas e repetidas como automação (simulação)",
            font=fonte(15), fill=AREIA)
    # corpo do gravador
    dr.rounded_rectangle([28, 84, 540, 404], 22, fill=PLASTICO, outline=PRETO, width=4)
    # fita
    dr.rounded_rectangle([52, 104, 516, 316], 16, fill=FITA, outline=PRETO, width=3)
    for px, py in [(68, 120), (500, 120), (68, 300), (500, 300)]:
        dr.ellipse([px - 8, py - 8, px + 8, py + 8], fill=PRETO)
        dr.line([(px - 5, py), (px + 5, py)], fill=(138, 122, 99), width=3)
    # etiqueta
    dr.rounded_rectangle([76, 122, 492, 262], 10, fill=ETIQUETA)
    dr.rounded_rectangle([76, 122, 492, 158], 10, fill=VERMELHO)
    dr.rectangle([76, 146, 492, 158], fill=VERMELHO)
    dr.text((284, 130), "Fechar o relatório da manhã", font=fonte(17, True),
            fill=CREME, anchor="ma")
    # janela + carretéis
    dr.rounded_rectangle([116, 172, 452, 240], 34, fill=FUNDO)
    dr.rectangle([196, 198, 372, 214], fill=(15, 12, 10))
    carretel(dr, 164, 206, 30, t * 360)
    carretel(dr, 404, 206, 30, t * 360)
    dr.text((284, 242), "9 passos · 9 ok · 4330ms simulados", font=fonte(13),
            fill=(93, 74, 51), anchor="ma")
    # trapézio
    dr.polygon([(150, 316), (418, 316), (386, 268), (182, 268)],
               fill=(46, 37, 31), outline=PRETO)
    # botões REC / PLAY / STOP + contador
    botoes = [(56, VERMELHO, "● REC"), (172, VERDE, "▶ PLAY"), (288, (93, 74, 51), "■ STOP")]
    for x, cor, rotulo in botoes:
        dr.rounded_rectangle([x, 336, x + 104, 384], 10, fill=cor, outline=PRETO, width=3)
        dr.text((x + 52, 350), rotulo, font=fonte(15, True), fill=CREME, anchor="ma")
    contador = int(t * 4330 / 10)
    dr.rounded_rectangle([404, 336, 516, 384], 8, fill=PRETO, outline=(93, 74, 51), width=2)
    dr.text((460, 348), f"{contador:04d}", font=fonte(22, True),
            fill=(232, 220, 192), anchor="ma")
    # lista de faixas à direita
    dr.rounded_rectangle([560, 84, 792, 404], 8, fill=ETIQUETA)
    dr.text((576, 96), "LISTA DE FAIXAS", font=fonte(14, True), fill=TINTA)
    tocadas = int(t * len(FAIXAS) + 0.999) if t > 0 else 0
    y = 126
    for i, (id_, acao, ms) in enumerate(FAIXAS):
        cor = TINTA if i < tocadas else (170, 150, 120)
        dr.text((576, y), f"{i + 1}. {id_}", font=fonte(12, i < tocadas), fill=cor)
        dr.text((576, y + 15), f"{acao} · {ms}ms", font=fonte(11), fill=MARROM)
        if i < tocadas:
            dr.text((776, y), "OK", font=fonte(12, True), fill=VERDE, anchor="ra")
        y += 31
    dr.text((28, 424), "127.0.0.1:6840 · nenhum aplicativo controlado · segredos mascarados (••••)",
            font=fonte(14), fill=AREIA)
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(1.0).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(i / 11) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=180, loop=0)
    print("print.png e demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
