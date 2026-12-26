#!/usr/bin/env python3
"""Fabrique les fonds du bureau FoxcyanOS (barre, fenêtres surgissantes, info-bulles) en dégradé cyan sombre."""
import os
R = os.path.join(os.path.dirname(__file__), '..', 'systeme/usr/share/plasma/desktoptheme/foxcyan')

def fond(chemin, haut, bas, r, trait, marge, op, h=None, ombre=0):
    """haut, bas : couleurs du dégradé vertical ; h : couleurs du dégradé horizontal posé par-dessus (barre)."""
    o = []; defs = []
    def grad(i, stops, vertical=True):
        defs.append(f'<linearGradient id="{i}" x1="0" y1="0" x2="{0 if vertical else 1}" y2="{1 if vertical else 0}">' + ''.join(f'<stop offset="{a}" stop-color="{c}" stop-opacity="{q}"/>' for a, c, q in stops) + '</linearGradient>')
    grad('v', [(0, haut, op), (1, bas, op)]); W = 200; H = 60
    if h: grad('h', [(a, c, q) for a, c, q in h], False); grad('l', [(0, '#00e5ff', .10), (.3, '#00e5ff', .45), (.5, '#7df3ff', .85), (.7, '#00e5ff', .45), (1, '#00e5ff', .10)], False)
    x0 = y0 = 20
    def coin(i, x, y, cx, cy, coul):
        # quart de disque de rayon r, centre (cx,cy) dans le carré r×r placé en (x,y)
        sx = 0 if cx else r; sy = 0 if cy else r
        X = x + cx * r; Y = y + cy * r
        ax, ay = x + (0 if cx else r), Y; bx, by = X, y + (0 if cy else r); s = 1 if cx == cy else 0
        k = r - 1; ix = X - k if cx else X + k; iy = Y - k if cy else Y + k
        o.append(f'<g id="{i}"><rect x="{x}" y="{y}" width="{r}" height="{r}" fill="#000" fill-opacity="0"/><path d="M{X} {Y}L{ax} {ay}A{r} {r} 0 0 {s} {bx} {by}Z" fill="{coul}" fill-opacity="{op}"/>'
                 f'<path d="M{ax} {ay}A{r} {r} 0 0 {s} {bx} {by}L{X} {iy}A{k} {k} 0 0 {1-s} {ix} {Y}Z" fill="{trait[0]}" fill-opacity="{trait[1]}"/></g>')
    coin('topleft', x0, y0, 1, 1, haut); coin('topright', x0 + 260, y0, 0, 1, haut); coin('bottomleft', x0, y0 + 120, 1, 0, bas); coin('bottomright', x0 + 260, y0 + 120, 0, 0, bas)
    def bord(i, x, y, w, hh, coul, tx, ty, tw, th, t=None):
        plus = f'<rect x="{x}" y="{y}" width="{w}" height="{hh}" fill="url(#h)"/>' if h and i in ('top', 'bottom') else ''
        ligne = 'url(#l)' if h and i == 'top' else trait[0]; q = 1 if h and i == 'top' else trait[1]
        o.append(f'<g id="{i}"><rect x="{x}" y="{y}" width="{w}" height="{hh}" fill="{coul}" fill-opacity="{1 if "url" in coul else op}"/>{plus}<rect x="{tx}" y="{ty}" width="{tw}" height="{th}" fill="{ligne}" fill-opacity="{q}"/></g>')
    bord('top', x0 + 40, y0, W, r, haut, x0 + 40, y0, W, 1); bord('bottom', x0 + 40, y0 + 120, W, r, bas, x0 + 40, y0 + 120 + r - 1, W, 1)
    bord('left', x0, y0 + 40, r, H, 'url(#v)', x0, y0 + 40, 1, H); bord('right', x0 + 260, y0 + 40, r, H, 'url(#v)', x0 + 260 + r - 1, y0 + 40, 1, H)
    o.append(f'<g id="center"><rect x="{x0+40}" y="{y0+40}" width="{W}" height="{H}" fill="url(#v)"/>' + (f'<rect x="{x0+40}" y="{y0+40}" width="{W}" height="{H}" fill="url(#h)"/>' if h else '') + '</g>')
    # découpe pour le flou derrière la fenêtre
    Y = 220
    for i, x, y, w, hh in (('top', 60, Y, W, r), ('bottom', 60, Y + 120, W, r), ('left', 20, Y + 40, r, H), ('right', 280, Y + 40, r, H), ('center', 60, Y + 40, W, H)): o.append(f'<rect id="mask-{i}" x="{x}" y="{y}" width="{w}" height="{hh}" fill="#000"/>')
    for i, x, y, cx, cy in (('topleft', 20, Y, 1, 1), ('topright', 280, Y, 0, 1), ('bottomleft', 20, Y + 120, 1, 0), ('bottomright', 280, Y + 120, 0, 0)):
        X = x + cx * r; YY = y + cy * r; ax = x + (0 if cx else r); by = y + (0 if cy else r); s = 1 if cx == cy else 0
        o.append(f'<g id="mask-{i}"><rect x="{x}" y="{y}" width="{r}" height="{r}" fill-opacity="0"/><path d="M{X} {YY}L{ax} {YY}A{r} {r} 0 0 {s} {X} {by}Z" fill="#000"/></g>')
    if ombre:
        n = ombre; Y = 420
        grad('ot', [(0, '#000', 0), (1, '#000', .38)]); grad('ob', [(0, '#000', .38), (1, '#000', 0)]); grad('ol', [(0, '#000', 0), (1, '#000', .38)], False); grad('or', [(0, '#000', .38), (1, '#000', 0)], False)
        for i, cx, cy in (('tl', 1, 1), ('tr', 0, 1), ('bl', 1, 0), ('br', 0, 0)): defs.append(f'<radialGradient id="o{i}" cx="{cx}" cy="{cy}" r="1" fx="{cx}" fy="{cy}"><stop offset="0" stop-color="#000" stop-opacity=".38"/><stop offset="1" stop-color="#000" stop-opacity="0"/></radialGradient>')
        for i, x, y, w, hh, g in (('top', 60, Y, W, n, 'ot'), ('bottom', 60, Y + 120, W, n, 'ob'), ('left', 20, Y + 40, n, H, 'ol'), ('right', 280, Y + 40, n, H, 'or'), ('topleft', 20, Y, n, n, 'otl'), ('topright', 280, Y, n, n, 'otr'), ('bottomleft', 20, Y + 120, n, n, 'obl'), ('bottomright', 280, Y + 120, n, n, 'obr')): o.append(f'<rect id="shadow-{i}" x="{x}" y="{y}" width="{w}" height="{hh}" fill="url(#{g})"/>')
        o.append(f'<rect id="shadow-center" x="60" y="{Y+40}" width="{W}" height="{H}" fill="#000" fill-opacity="0"/>')
        for c in ('top', 'bottom', 'left', 'right'): o.append(f'<rect id="shadow-hint-{c}-margin" x="400" y="{Y}" width="{n}" height="{n}" fill-opacity="0"/>')
    for i, c in enumerate(('top', 'bottom', 'left', 'right')): o.append(f'<rect id="hint-{c}-margin" x="{400+i*30}" y="20" width="{marge}" height="{marge}" fill-opacity="0"/>')
    o.append('<rect id="hint-stretch-borders" x="400" y="80" width="5" height="5" fill-opacity="0"/>')
    f = os.path.join(R, chemin); os.makedirs(os.path.dirname(f), exist_ok=True)
    open(f, 'w').write(f'<svg xmlns="http://www.w3.org/2000/svg" width="560" height="620" viewBox="0 0 560 620"><defs>{"".join(defs)}</defs>\n' + '\n'.join(o) + '\n</svg>\n')

cyan = ('#00e5ff', .30)
fond('widgets/panel-background.svg', '#0b2f3a', '#03090c', 10, cyan, 3, .93, h=[(0, '#00171d', .55), (.5, '#00b8d4', .16), (1, '#00171d', .55)], ombre=12)
fond('dialogs/background.svg', '#0a2a34', '#03090d', 14, cyan, 8, .96, ombre=18)
fond('widgets/background.svg', '#0a2a34', '#03090d', 14, cyan, 8, .94, ombre=14)
fond('widgets/tooltip.svg', '#0b2f3a', '#040d11', 12, cyan, 6, .97, ombre=14)
