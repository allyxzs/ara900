#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara900 demo` — tarefas, agentes, inícios e fins parseados
na hora. Cena: central de despacho ferroviário, um trilho por agente."""
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, tam)


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif-Italic.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)  # noqa: E731

CORES = {"Alfa": (200, 67, 60), "Bravo": (46, 111, 142),
         "Charlie": (63, 125, 78), "Delta": (176, 125, 43)}


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara900"), "demo"],
                           capture_output=True, text=True, check=True, cwd=RAIZ).stdout
    tarefas = []
    for m in re.finditer(r"^(T\d+)\s+(.+?)\s{2,}(\w+)\s+(\d+)min\s+(\d+)min\s+\d+min\s*(\*)?",
                         saida, re.M):
        tarefas.append({"id": m.group(1), "titulo": m.group(2).strip(),
                        "agente": m.group(3), "inicio": int(m.group(4)),
                        "fim": int(m.group(5)), "critica": bool(m.group(6))})
    makespan = int(re.search(r"makespan_min: (\d+)", saida).group(1))
    critico = re.search(r"caminho_critico: (.+?) \(", saida).group(1)
    if len(tarefas) != 8:
        sys.exit(f"demo inesperada: {len(tarefas)} tarefas parseadas")
    return tarefas, makespan, critico


def cena(tarefas, makespan, critico, reveladas=8, luz=2, cursor=1.0):
    img = Image.new("RGB", (L, A), (23, 35, 29))
    d = ImageDraw.Draw(img, "RGBA")
    d.rectangle([8, 8, L - 8, A - 8], outline=(201, 164, 92), width=3)
    d.text((32, 22), "ARA 900 · Central de Despacho", font=SERIF_B(25), fill=(242, 228, 196))
    d.text((32, 56), "Orquestrador Multiagente — agentes simulados, sem IA",
           font=SERIF_I(14), fill=(185, 199, 180))
    # sinal ferroviário no canto
    d.rounded_rectangle([748, 18, 782, 96], 14, fill=(12, 18, 14), outline=(51, 71, 58), width=2)
    for i, cor in enumerate([(209, 75, 63), (232, 185, 60), (87, 196, 106)]):
        y = 36 + i * 22
        ativo = i == luz
        d.ellipse([758, y - 8, 774, y + 8], fill=cor if ativo else (42, 53, 44))
    agentes = ["Alfa", "Bravo", "Charlie", "Delta"]
    x0, x1 = 150, 790
    for i, agente in enumerate(agentes):
        y = 118 + i * 66
        d.text((32, y + 4), agente, font=SERIF_B(17), fill=(242, 228, 196))
        for x in range(x0, x1, 20):  # dormentes
            d.line([(x, y + 2), (x, y + 34)], fill=(61, 44, 28), width=5)
        d.line([(x0, y + 8), (x1, y + 8)], fill=(125, 143, 128), width=3)
        d.line([(x0, y + 28), (x1, y + 28)], fill=(125, 143, 128), width=3)
    ordenadas = sorted(tarefas, key=lambda t: (t["inicio"], t["id"]))
    for t in ordenadas[:reveladas]:
        y = 118 + agentes.index(t["agente"]) * 66
        xa = x0 + t["inicio"] / makespan * (x1 - x0)
        xb = x0 + t["fim"] / makespan * (x1 - x0)
        d.rounded_rectangle([xa, y, xb, y + 36], 5, fill=CORES[t["agente"]],
                            outline=(242, 228, 196) if t["critica"] else (12, 18, 14),
                            width=2 if t["critica"] else 1)
        d.text(((xa + xb) / 2, y + 18), t["id"], font=MONO(13),
               fill=(255, 248, 231), anchor="mm")
    cx = x0 + cursor * (x1 - x0)
    d.line([(cx, 108), (cx, 108 + 4 * 66)], fill=(232, 207, 154), width=2)
    d.text((32, A - 58), f"makespan {makespan} min · caminho crítico {critico}",
           font=MONO(14), fill=(232, 207, 154))
    d.text((32, A - 34), "borda clara = caminho crítico · eixo em minutos · 127.0.0.1:9000",
           font=MONO(12), fill=(143, 167, 147))
    return img


def main():
    tarefas, makespan, critico = ler_demo()
    cena(tarefas, makespan, critico).save(RAIZ / "assets" / "print.png")
    quadros = []
    for i in range(12):
        reveladas = min(8, 1 + i)
        luz = 0 if i < 2 else (1 if i < 4 else 2)
        quadros.append(cena(tarefas, makespan, critico, reveladas, luz, i / 11))
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print("assets gerados: print.png e demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
