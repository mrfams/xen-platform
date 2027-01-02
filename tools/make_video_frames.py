import os
from PIL import Image, ImageDraw, ImageFont

W, H = 1920, 1080
FRAMES = "assets/video/frames"
os.makedirs(FRAMES, exist_ok=True)

# fonts
def font(name, size):
    return ImageFont.truetype(name, size)

F_TITLE = "C:/Windows/Fonts/segoeui.ttf"
F_TITLE_B = "C:/Windows/Fonts/segoeuib.ttf"
F_MONO = "C:/Windows/Fonts/consola.ttf"
F_MONO_B = "C:/Windows/Fonts/consolab.ttf"
F_BODY = "C:/Windows/Fonts/calibri.ttf"
F_BODY_B = "C:/Windows/Fonts/calibrib.ttf"

def new(bg):
    return Image.new("RGB", (W, H), bg)

def draw_centered(draw, text, y, f, color, maxw=None):
    lines = text.split("\n")
    for i, line in enumerate(lines):
        bbox = draw.textbbox((0,0), line, font=f)
        tw = bbox[2]-bbox[0]
        th = bbox[3]-bbox[1]
        x = (W - tw)//2
        draw.text((x, y + i*(th+8)), line, font=f, fill=color)

def draw_card(draw, x, y, w, h, fill=(255,255,255), radius=16, border=None):
    draw.rounded_rectangle((x,y,x+w,y+h), radius=radius, fill=fill, outline=border, width=2 if border else 0)

def save(img, name):
    img.save(os.path.join(FRAMES, name))
    print("saved", name)

# colors
OFFWHITE = (248, 246, 240)
DARK = (18, 20, 28)
LIGHTGRAY = (236, 236, 238)
CARD = (255, 255, 255)
INDIGO = (79, 70, 229)
GRAY = (90, 90, 95)
DARKTEXT = (30, 30, 35)

# ---- Shot 1: crowded ERP menu (problem) ----
img = new(DARK)
d = ImageDraw.Draw(img)
# dense grid of small rectangles simulating crowded menu
for r in range(12):
    for c in range(8):
        x = 60 + c*220
        y = 60 + r*80
        w = 200
        h = 60
        d.rounded_rectangle((x,y,x+w,y+h), radius=6, fill=(40,42,52), outline=(60,62,72))
        # label line
        d.rectangle((x+12,y+18,x+120,y+22), fill=(80,82,92))
        d.rectangle((x+12,y+34,x+80,y+38), fill=(70,72,82))
# overlay text
f_big = ImageFont.truetype(F_TITLE_B, 72)
draw_centered(d, "Your ERP has 400 menus.", H//2 - 60, f_big, (230,230,235))
f_sub = ImageFont.truetype(F_BODY, 40)
draw_centered(d, "Your people spend the week inside them.", H//2 + 40, f_sub, (180,180,185))
save(img, "01_crowded.png")

# ---- Shot 2: typed prompt + answer (hook) ----
img = new(OFFWHITE)
d = ImageDraw.Draw(img)
f_mono = ImageFont.truetype(F_MONO, 46)
f_mono_b = ImageFont.truetype(F_MONO_B, 46)
# prompt
prompt = "Why did payroll cost rise this month?"
ans = "December run: 18 people. Two new hires. One overtime line above range. Pay run PR-2026-12."
# prompt line with cursor
px = 160
py = 260
d.text((px, py), "> " + prompt, font=f_mono, fill=DARKTEXT)
# cursor
bbox = d.textbbox((0,0), "> " + prompt, font=f_mono)
cx = px + (bbox[2]-bbox[0]) + 6
d.rectangle((cx, py+4, cx+3, py+46), fill=INDIGO)
# answer
ay = py + 90
d.text((px, ay), ans, font=f_mono_b, fill=INDIGO)
# caption
f_cap = ImageFont.truetype(F_BODY, 34)
draw_centered(d, "The agent answers from the real ledger.", H - 120, f_cap, GRAY)
save(img, "02_hook.png")

# ---- Shot 3: title card ----
img = new(OFFWHITE)
d = ImageDraw.Draw(img)
f_t = ImageFont.truetype(F_TITLE_B, 120)
draw_centered(d, "Xeem.", H//2 - 120, f_t, DARKTEXT)
f_t2 = ImageFont.truetype(F_TITLE, 64)
draw_centered(d, "The agentic ERP.", H//2 + 20, f_t2, GRAY)
f_cap = ImageFont.truetype(F_BODY, 34)
draw_centered(d, "Work done by agents. Approved by people.", H - 120, f_cap, GRAY)
save(img, "03_title.png")

# helper: product card layout
def product_shot(filename, caption, card_lines, accent=None):
    img = new(LIGHTGRAY)
    d = ImageDraw.Draw(img)
    # floating card
    cw, ch = 900, 420
    cx = (W - cw)//2
    cy = (H - ch)//2 - 40
    draw_card(d, cx, cy, cw, ch, fill=CARD, border=(220,220,225))
    # header bar
    d.rounded_rectangle((cx, cy, cx+cw, cy+56), radius=16, fill=(245,245,248))
    d.rectangle((cx, cy+40, cx+cw, cy+56), fill=(245,245,248))
    f_hdr = ImageFont.truetype(F_BODY_B, 26)
    d.text((cx+24, cy+16), "Xeem  /  Waiting inbox", font=f_hdr, fill=GRAY)
    # lines
    f_line = ImageFont.truetype(F_BODY, 30)
    f_lineb = ImageFont.truetype(F_BODY_B, 30)
    y = cy + 80
    for line in card_lines:
        bold = line.startswith("**")
        txt = line.replace("**","")
        f = f_lineb if bold else f_line
        color = DARKTEXT if not bold else INDIGO
        d.text((cx+32, y), txt, font=f, fill=color)
        y += 46
    # caption
    f_cap = ImageFont.truetype(F_BODY, 34)
    draw_centered(d, caption, H - 120, f_cap, GRAY)
    save(img, filename)

# ---- Shot 4: waiting inbox bill ----
product_shot("04_inbox_bill.png", "The work comes to you.", [
    "Bill  |  Meridian Print",
    "INV-2041  |  $4,830.00  |  due 28 Dec",
    "",
    "Status: waiting for review",
    "Vendor: Meridian Print Co.",
], )
# ---- Shot 5: same inbox payroll ----
product_shot("05_inbox_payroll.png", "Nothing waits in a menu.", [
    "Payroll  |  December",
    "18 people  |  draft ready  |  2 flags",
    "",
    "Status: ready to review",
    "Pack: Kenya 2026",
])
# ---- Shot 6: agent chat ----
img = new(LIGHTGRAY)
d = ImageDraw.Draw(img)
cw, ch = 900, 420
cx = (W-cw)//2; cy = (H-ch)//2 - 40
draw_card(d, cx, cy, cw, ch, fill=CARD, border=(220,220,225))
f_hdr = ImageFont.truetype(F_BODY_B, 26)
d.text((cx+24, cy+16), "Xeem  /  Agent", font=f_hdr, fill=GRAY)
f_line = ImageFont.truetype(F_BODY, 30)
f_lineb = ImageFont.truetype(F_BODY_B, 30)
# user message bubble
d.rounded_rectangle((cx+32, cy+80, cx+cw-32, cy+130), radius=12, fill=(230,230,245))
d.text((cx+48, cy+92), "Prepare December payroll. Check for anything odd.", font=f_line, fill=DARKTEXT)
f_cap = ImageFont.truetype(F_BODY, 34)
draw_centered(d, "Ask in plain words.", H - 120, f_cap, GRAY)
save(img, "06_agent_chat.png")

# ---- Shot 7: agent reply ----
img = new(LIGHTGRAY)
d = ImageDraw.Draw(img)
cw, ch = 900, 420
cx = (W-cw)//2; cy = (H-ch)//2 - 40
draw_card(d, cx, cy, cw, ch, fill=CARD, border=(220,220,225))
f_hdr = ImageFont.truetype(F_BODY_B, 26)
d.text((cx+24, cy+16), "Xeem  /  Agent", font=f_hdr, fill=GRAY)
f_line = ImageFont.truetype(F_BODY, 30)
steps = [
    "1. Read people (18)",
    "2. Applied Kenya 2026 pack",
    "3. Two flags found",
    "4. Draft pay run PR-2026-12",
]
y = cy + 80
for s in steps:
    d.text((cx+48, y), s, font=f_line, fill=DARKTEXT)
    y += 50
f_cap = ImageFont.truetype(F_BODY, 34)
draw_centered(d, "Xeem reads the record.", H - 120, f_cap, GRAY)
save(img, "07_agent_reply.png")

# ---- Shot 8: review card ----
img = new(LIGHTGRAY)
d = ImageDraw.Draw(img)
cw, ch = 900, 420
cx = (W-cw)//2; cy = (H-ch)//2 - 40
draw_card(d, cx, cy, cw, ch, fill=CARD, border=(220,220,225))
f_hdr = ImageFont.truetype(F_BODY_B, 26)
d.text((cx+24, cy+16), "Xeem  /  Review pay run", font=f_hdr, fill=GRAY)
f_line = ImageFont.truetype(F_BODY, 30)
f_lineb = ImageFont.truetype(F_BODY_B, 30)
d.text((cx+48, cy+80), "Draft pay run  |  18 people", font=f_line, fill=DARKTEXT)
d.text((cx+48, cy+130), "Gross: $86,420.00", font=f_lineb, fill=INDIGO)
# approve button
bx, by = cx+48, cy+220
d.rounded_rectangle((bx, by, bx+260, by+56), radius=12, fill=INDIGO)
f_btn = ImageFont.truetype(F_BODY_B, 28)
d.text((bx+40, by+14), "Review pay run", font=f_btn, fill=(255,255,255))
f_cap = ImageFont.truetype(F_BODY, 34)
draw_centered(d, "You make the call.", H - 120, f_cap, GRAY)
save(img, "08_review.png")

# ---- Shot 9: approve ----
img = new(LIGHTGRAY)
d = ImageDraw.Draw(img)
cw, ch = 900, 420
cx = (W-cw)//2; cy = (H-ch)//2 - 40
draw_card(d, cx, cy, cw, ch, fill=CARD, border=(220,220,225))
f_hdr = ImageFont.truetype(F_BODY_B, 26)
d.text((cx+24, cy+16), "Xeem  /  Posted", font=f_hdr, fill=GRAY)
f_big = ImageFont.truetype(F_TITLE_B, 52)
draw_centered(d, "Approved. Posted.", cy + 120, f_big, (34,139,34))
f_line = ImageFont.truetype(F_BODY, 30)
draw_centered(d, "Audit row written.", cy + 200, f_line, GRAY)
f_cap = ImageFont.truetype(F_BODY, 34)
draw_centered(d, "One click. One record.", H - 120, f_cap, GRAY)
save(img, "09_approve.png")

# ---- Shot 10: rule card ----
img = new(LIGHTGRAY)
d = ImageDraw.Draw(img)
cw, ch = 900, 420
cx = (W-cw)//2; cy = (H-ch)//2 - 40
draw_card(d, cx, cy, cw, ch, fill=CARD, border=(220,220,225))
f_hdr = ImageFont.truetype(F_BODY_B, 26)
d.text((cx+24, cy+16), "Xeem  /  Rule", font=f_hdr, fill=GRAY)
f_mono = ImageFont.truetype(F_MONO, 28)
d.text((cx+48, cy+90), "Overtime after 9 pm on weekdays.", font=f_mono, fill=DARKTEXT)
d.text((cx+48, cy+135), "1.5 x base rate.", font=f_mono, fill=DARKTEXT)
d.text((cx+48, cy+180), "Tested: PASS", font=f_mono, fill=(34,139,34))
f_cap = ImageFont.truetype(F_BODY, 34)
draw_centered(d, "Rules are data.", H - 120, f_cap, GRAY)
save(img, "10_rule.png")

# ---- Shot 11: country packs ----
img = new(LIGHTGRAY)
d = ImageDraw.Draw(img)
cw, ch = 900, 420
cx = (W-cw)//2; cy = (H-ch)//2 - 40
draw_card(d, cx, cy, cw, ch, fill=CARD, border=(220,220,225))
f_hdr = ImageFont.truetype(F_BODY_B, 26)
d.text((cx+24, cy+16), "Xeem  /  Country packs", font=f_hdr, fill=GRAY)
packs = ["US", "UK", "Gambia", "Kenya", "Nigeria", "Tanzania"]
f_p = ImageFont.truetype(F_BODY_B, 40)
x = cx + 48
y = cy + 100
for i, p in enumerate(packs):
    col = i % 3
    row = i // 3
    px = cx + 48 + col*290
    py = cy + 100 + row*110
    d.rounded_rectangle((px, py, px+240, py+70), radius=12, fill=(230,230,245))
    bbox = d.textbbox((0,0), p, font=f_p)
    tw = bbox[2]-bbox[0]
    d.text((px+(240-tw)//2, py+18), p, font=f_p, fill=INDIGO)
f_cap = ImageFont.truetype(F_BODY, 34)
draw_centered(d, "Any country. Any organization.", H - 120, f_cap, GRAY)
save(img, "11_packs.png")

# ---- Shot 12: guardrail (dark) ----
img = new(DARK)
d = ImageDraw.Draw(img)
f_big = ImageFont.truetype(F_TITLE_B, 56)
draw_centered(d, "The agent cannot approve,", H//2 - 80, f_big, (230,230,235))
draw_centered(d, "post, or pay money.", H//2 - 10, f_big, (230,230,235))
f_sub = ImageFont.truetype(F_BODY, 34)
draw_centered(d, "Autonomy with a brake.", H//2 + 80, f_sub, (160,160,170))
f_cap = ImageFont.truetype(F_BODY, 30)
draw_centered(d, "Enforced in the service layer.", H - 120, f_cap, (120,120,130))
save(img, "12_guardrail.png")

# ---- Shot 13: audit trail ----
img = new(LIGHTGRAY)
d = ImageDraw.Draw(img)
cw, ch = 900, 420
cx = (W-cw)//2; cy = (H-ch)//2 - 40
draw_card(d, cx, cy, cw, ch, fill=CARD, border=(220,220,225))
f_hdr = ImageFont.truetype(F_BODY_B, 26)
d.text((cx+24, cy+16), "Xeem  /  Audit trail", font=f_hdr, fill=GRAY)
f_mono = ImageFont.truetype(F_MONO, 24)
rows = [
    "actor: human  |  action: approve  |  time: 09:14",
    "before: draft pay run  |  after: posted",
    "actor: agent  |  action: draft  |  time: 09:12",
    "before: none  |  after: draft created",
]
y = cy + 80
for r in rows:
    d.text((cx+32, y), r, font=f_mono, fill=DARKTEXT)
    y += 46
f_cap = ImageFont.truetype(F_BODY, 34)
draw_centered(d, "Everything on the record.", H - 120, f_cap, GRAY)
save(img, "13_audit.png")

# ---- Shot 14: CTA ----
img = new(OFFWHITE)
d = ImageDraw.Draw(img)
f_big = ImageFont.truetype(F_TITLE_B, 80)
draw_centered(d, "Start free.", H//2 - 60, f_big, DARKTEXT)
f_sub = ImageFont.truetype(F_BODY, 40)
draw_centered(d, "No card needed.", H//2 + 40, f_sub, GRAY)
f_cap = ImageFont.truetype(F_BODY, 30)
draw_centered(d, "xeem.example.com", H - 120, f_cap, INDIGO)
save(img, "14_cta.png")

# ---- Shot 15: end card ----
img = new(OFFWHITE)
d = ImageDraw.Draw(img)
f_logo = ImageFont.truetype(F_TITLE_B, 96)
draw_centered(d, "Xeem", H//2 - 80, f_logo, DARKTEXT)
f_tag = ImageFont.truetype(F_BODY, 36)
draw_centered(d, "Work done by agents. Approved by people.", H//2 + 20, f_tag, GRAY)
f_url = ImageFont.truetype(F_BODY, 30)
draw_centered(d, "xeem.example.com", H - 120, f_url, INDIGO)
save(img, "15_end.png")
print("ALL FRAMES DONE")
