"""Models and renders the Debugger's kit of parts in Blender 5.x.

    blender -b --factory-startup -P build_kit.py -- OUT_DIR [SAMPLES] [PART...]

Every part is one PNG, seen square on, at 1 unit = 1 window pixel. The lights
are suns and an even sky, so a face's brightness depends only on which way it
points, never on where it is: that is what lets a part be cut in nine and
stretched. They are balanced so a surface facing the camera renders in exactly
its own colour, which keeps the design's tokens (docs/design/ui.md, 2) true.
Key warm from the upper left, fill cool from the right, as build_tv.py has it.

X is right, Y is up the screen, Z is toward the viewer.
"""
import math
import os
import struct
import sys
import tempfile
import zlib

import bpy
from mathutils import Vector

TAU = 2 * math.pi


def srgb(h):
    c = [int(h[i:i + 2], 16) / 255 for i in (0, 2, 4)]
    return tuple(x / 12.92 if x <= 0.04045 else ((x + 0.055) / 1.055) ** 2.4 for x in c)


# ---- Colours. PLATE and WELL are the bezel and well tokens (tokens.go). The
# plate is dark enough for dim text on the grain's lightest pixels. FRAME is the
# mainframe's, which its texture darkens a little.
PLATE, FRAME = srgb("2F3B45"), srgb("222A31")
WELL, KEY, SILK = srgb("171E23"), srgb("42515E"), srgb("CFD6DB")
RUBBER, STEEL = srgb("15191C"), srgb("8C959C")
CH3, CH4 = srgb("D46BB3"), srgb("7CC46A")
CH3_UNLIT = srgb("5A3650")  # the lens is lit too, so it renders as #744665


# ---- Materials ---------------------------------------------------------------
def material(name, color, rough=0.6, metal=0.0, spec=0.0, glow=0.0):
    m = bpy.data.materials.new(name)
    m.use_nodes = True
    b = next(n for n in m.node_tree.nodes if n.type == "BSDF_PRINCIPLED")
    b.inputs["Base Color"].default_value = (*color, 1)
    b.inputs["Roughness"].default_value = rough
    b.inputs["Metallic"].default_value = metal
    b.inputs["Specular IOR Level"].default_value = spec
    if glow:
        b.inputs["Emission Color"].default_value = (*color, 1)
        b.inputs["Emission Strength"].default_value = glow
    return m


def tiling_grain(m, size, across, down, depth, detail=3.0):
    """Bumps m with noise that repeats exactly every size pixels.

    Each axis is wrapped round a circle, and the two circles are the four
    dimensions of the noise. A bigger circle is a finer grain on that axis.
    """
    nt = m.node_tree
    b = next(n for n in nt.nodes if n.type == "BSDF_PRINCIPLED")

    def math_node(op, a, k=None):
        n = nt.nodes.new("ShaderNodeMath")
        n.operation = op
        nt.links.new(a, n.inputs[0])
        if k is not None:
            n.inputs[1].default_value = k
        return n.outputs[0]

    pos = nt.nodes.new("ShaderNodeNewGeometry").outputs["Position"]
    sep = nt.nodes.new("ShaderNodeSeparateXYZ")
    nt.links.new(pos, sep.inputs[0])
    out = []
    for axis, r in ((0, across), (1, down)):
        turn = math_node("MULTIPLY", sep.outputs[axis], TAU / size)
        out += [math_node("MULTIPLY", math_node(f, turn), r) for f in ("COSINE", "SINE")]
    vec = nt.nodes.new("ShaderNodeCombineXYZ")
    for i in range(3):
        nt.links.new(out[i], vec.inputs[i])
    n = nt.nodes.new("ShaderNodeTexNoise")
    n.noise_dimensions = "4D"
    n.inputs["Scale"].default_value = 1.0
    n.inputs["Detail"].default_value = detail
    nt.links.new(vec.outputs[0], n.inputs["Vector"])
    nt.links.new(out[3], n.inputs["W"])
    bump = nt.nodes.new("ShaderNodeBump")
    bump.inputs["Strength"].default_value = 1.0
    bump.inputs["Distance"].default_value = depth
    nt.links.new(n.outputs[0], bump.inputs["Height"])
    nt.links.new(bump.outputs[0], b.inputs["Normal"])
    return m


# ---- Shapes ------------------------------------------------------------------
def mesh(name, verts, faces, mat, smooth=40):
    me = bpy.data.meshes.new(name)
    me.from_pydata(verts, [], faces)
    me.validate()
    me.materials.append(mat)
    if smooth:
        me.shade_smooth()
        me.set_sharp_from_angle(angle=math.radians(smooth))
    ob = bpy.data.objects.new(name, me)
    bpy.context.collection.objects.link(ob)
    return ob


ARC = 10


def ring(w, h, r, z, cx=0, cy=0):
    """A rounded rectangle, anticlockwise."""
    r = max(0.01, min(r, w / 2, h / 2))
    pts = []
    for sx, sy, a0 in ((1, 1, 0), (-1, 1, 90), (-1, -1, 180), (1, -1, 270)):
        for i in range(ARC + 1):
            a = math.radians(a0 + 90 * i / ARC)
            pts.append((cx + sx * (w / 2 - r) + r * math.cos(a), cy + sy * (h / 2 - r) + r * math.sin(a), z))
    return pts


def loft(name, w, h, r, profile, mat, cap=None, cx=0, cy=0):
    """Joins rings of a w x h rounded rectangle, outermost first. profile is
    (inset, z) pairs; cap closes the last ring with a face of that material."""
    loops = [ring(w - 2 * i, h - 2 * i, r - i, z, cx, cy) for i, z in profile]
    n = len(loops[0])
    v = [p for lp in loops for p in lp]
    f = [(a * n + i, a * n + (i + 1) % n, (a + 1) * n + (i + 1) % n, (a + 1) * n + i)
         for a in range(len(loops) - 1) for i in range(n)]
    ob = mesh(name, v, f, mat)
    if cap:
        mesh(name + " cap", loops[-1], [tuple(range(n))], cap, 0)
    return ob


def rounded(width, z0, z1, steps=6, start=0.0):
    """A quarter-round edge's profile, from z0 at the outside up to z1."""
    return [(start + width * (1 - math.cos(math.pi / 2 * i / steps)),
             z0 + (z1 - z0) * math.sin(math.pi / 2 * i / steps)) for i in range(steps + 1)]


def catcher():
    s = 4000
    ob = mesh("Shadow catcher", [(-s, -s, 0), (s, -s, 0), (s, s, 0), (-s, s, 0)], [(0, 1, 2, 3)],
              material("Catcher", (0.5, 0.5, 0.5)), 0)
    ob.is_shadow_catcher = True


def sheet(mat):
    s = 4000
    mesh("Sheet", [(-s, -s, 0), (s, -s, 0), (s, s, 0), (-s, s, 0)], [(0, 1, 2, 3)], mat, 0)


# ---- The parts: each returns its image's width and height ----------------------
def powder():       # tiles: the trays' faces
    sheet(tiling_grain(material("Powder", PLATE), 256, 40, 40, 0.9))
    return 256, 256


def mainframe():    # tiles: the mainframe's face, a heavier crackle finish
    sheet(tiling_grain(material("Crackle", FRAME), 256, 22, 22, 5.0, 4))
    return 256, 256


def module():       # nine-slice, 32 (16 of shadow, 16 of module): a tray
    m, face = material("Module", PLATE, 0.4, spec=0.35), material("Face", PLATE)
    loft("Module", 80, 80, 7, [(0, 0), (0, 4)] + rounded(5, 4, 9), m, face)
    catcher()
    return 112, 112


def well():         # nine-slice, 7: 1 px of lip outside the well
    lip, floor = material("Lip", PLATE), material("Floor", WELL)
    loft("Well", 40, 40, 3, [(0, 0), (0.5, 0.15), (1.0, -0.2), (1.35, -3)], lip)
    mesh("Floor", ring(38, 38, 2.5, -3), [tuple(range(4 * (ARC + 1)))], floor, 0)
    return 40, 40


def key(color, height, rough=0.5, spec=0.2):
    def build():    # nine-slice, 9: 4 px of shadow round a 24 px key
        m, face = material("Key", color, rough, spec=spec), material("Face", color)
        loft("Key", 40, 24, 3.5, [(0, 0), (0, height * 0.4)] + rounded(2, height * 0.4, height), m, face)
        catcher()
        return 48, 32
    return build


def key_sunk(color):
    def build():    # the same key pushed in below its hole's rim
        rim, m = material("Rim", PLATE), material("Key", color, 0.5, spec=0.1)
        loft("Rim", 41, 25, 4, [(0, 0), (0.5, 0.1), (0.9, -0.2), (1.1, -4)], rim)
        loft("Key", 38.2, 22.2, 3, rounded(1.2, -4, -2.2), m, m)
        return 48, 32
    return build


def key_flush():    # disabled: only a hairline round it, nothing to press
    m = material("Flush", PLATE)
    loft("Gap", 40, 24, 3.5, [(0, 0), (0.4, -1.2), (0.9, -1.2), (1.3, 0)], m, m)
    return 48, 32


def round_key(color, height):
    def build():
        m = material("Round", color, 0.45, spec=0.2)
        loft("Round", 24, 24, 12, [(0, 0), (0, height * 0.4)] + rounded(3, height * 0.4, height), m, m)
        catcher()
        return 32, 32
    return build


def led(color, glow):
    def build():
        rim = material("Rim", RUBBER, 0.4, spec=0.4)
        lens = material("Lens", color, 0.25, spec=0.5, glow=glow)
        loft("Rim", 12, 12, 6, rounded(0.8, 0, 1.5) + [(1.4, 1.2), (1.5, 0)], rim)
        loft("Lens", 9, 9, 4.5, [(4.5 * (1 - math.cos(a)), 0.4 + 2.2 * math.sin(a))
                                 for a in (math.pi / 2 * i / 8 for i in range(9))][:-1], lens, lens)
        catcher()
        return 16, 16
    return build


def screw():
    m = material("Steel", STEEL, 0.38, metal=0.7, spec=0.5)
    slot = material("Slot", srgb("0B0D0F"))
    loft("Head", 14, 14, 7, [(0, 0), (0, 1)] + rounded(2.5, 1, 3), m, m)
    for a in (28, 118):
        c, s = math.cos(math.radians(a)), math.sin(math.radians(a))
        pts = [(x * c - y * s, x * s + y * c, 3.02) for x, y in ((-4, -0.9), (4, -0.9), (4, 0.9), (-4, 0.9))]
        mesh("Slot", pts, [(0, 1, 2, 3)], slot, 0)
    catcher()
    return 22, 22


def vent():         # nine-slice, 8: one louvre, 8 high
    lip, dark = material("Lip", FRAME, 0.5, spec=0.2), material("Inside", srgb("050607"))
    loft("Slot", 40, 8, 4, [(0, 0), (0.7, 0.5), (1.4, -0.3), (1.7, -6)], lip, dark)
    return 40, 8


def handle():       # nine-slice at its ends: a handle, 80 wide with its shadow
    m = material("Handle", srgb("5C666E"), 0.35, metal=0.4, spec=0.5)
    grip = material("Grip", RUBBER, 0.6, spec=0.25)
    for y in (-37, 37):
        loft("Foot", 24, 16, 4, [(0, 0), (0, 3)] + rounded(2, 3, 5), m, m, cy=y)
    loft("Bar", 14, 88, 6, [(0, 5), (0, 7)] + rounded(6, 7, 13), grip, grip)
    catcher()
    return 80, 136


def bezel(width, outer):
    def build():    # nine-slice: the bezel round the picture, which its hole is open for
        m = material("Bezel", RUBBER, 0.5, spec=0.35)
        hole = 64
        s = hole + 2 * width
        loft("Bezel", s, s, outer, [(0, 0), (0, width * 0.12)] + rounded(width * 0.18, width * 0.12, width * 0.3)
             + [(width * 0.42, width * 0.3), (width * 0.5, width * 0.25), (width, -width * 0.35)], m)
        return s, s
    return build


PARTS = {
    "powder": powder, "module": module, "well": well,
    "key-up": key(KEY, 3.5), "key-down": key_sunk(srgb("35424D")), "key-selected": key_sunk(SILK),
    "key-disabled": key_flush, "key-held": key(CH4, 2),
    "round-up": round_key(KEY, 3.5), "round-held": round_key(CH4, 2),
    "led-lit": led(CH3, 0.55), "led-unlit": led(CH3_UNLIT, 0),
    "mainframe": mainframe, "bezel": bezel(28, 14), "bezel-thin": bezel(7, 3),
    "handle": handle, "vent": vent, "screw": screw,
}
TILES = {"powder", "mainframe"}
SHADOWED = {"module", "key-up", "key-held", "round-up", "round-held", "led-lit", "led-unlit", "handle", "screw"}


# ---- Light, camera, render -----------------------------------------------------
def sun(name, toward, share, color, angle):
    """A sun giving a surface that faces the camera share of its brightness."""
    d = Vector(toward).normalized()
    light = bpy.data.lights.new(name, "SUN")
    light.energy, light.color, light.angle = share * math.pi / d.z, color, math.radians(angle)
    ob = bpy.data.objects.new(name, light)
    bpy.context.collection.objects.link(ob)
    ob.rotation_euler = d.to_track_quat("Z", "Y").to_euler()
    return [share * c for c in color]


def stage(w, h, samples, denoise):
    sc = bpy.context.scene
    key_ = sun("Lamp (warm key)", (-1.0, 1.25, 1.15), 0.66, (1.0, 0.92, 0.82), 24)
    fill = sun("Window (cool fill)", (1.4, 0.3, 1.0), 0.10, (0.70, 0.85, 1.0), 30)
    # The sky makes up what the suns leave, channel by channel, to exactly 1.
    world = bpy.data.worlds.new("Room")
    world.use_nodes = True
    sc.world = world
    bg = next((n for n in world.node_tree.nodes if n.type == "BACKGROUND"), None)
    if bg is None:
        bg = world.node_tree.nodes.new("ShaderNodeBackground")
        out = world.node_tree.nodes.new("ShaderNodeOutputWorld")
        world.node_tree.links.new(bg.outputs[0], out.inputs[0])
    bg.inputs[0].default_value = (*[1 - a - b for a, b in zip(key_, fill)], 1)
    bg.inputs[1].default_value = 1.0

    cam = bpy.data.cameras.new("Camera")
    cam.type, cam.ortho_scale, cam.clip_end = "ORTHO", max(w, h), 1000
    ob = bpy.data.objects.new("Camera", cam)
    ob.location = (0, 0, 200)
    sc.collection.objects.link(ob)
    sc.camera = ob

    r = sc.render
    r.engine = "CYCLES"
    r.film_transparent = True
    r.resolution_x, r.resolution_y, r.resolution_percentage = w, h, 100
    r.image_settings.file_format, r.image_settings.color_mode = "PNG", "RGBA"
    r.dither_intensity = 0
    sc.view_settings.view_transform = "Standard"
    sc.cycles.samples, sc.cycles.use_denoising = samples, denoise
    sc.cycles.use_adaptive_sampling = False
    sc.cycles.filter_width = 1.0


def finish(rendered, path, fade):
    """Writes the render as a plain PNG with no notes in it. With fade, its
    outermost pixels fade out, so a shadow doesn't end in a visible square."""
    img = bpy.data.images.load(rendered)
    img.alpha_mode = "CHANNEL_PACKED"  # keep the colours as stored
    w, h = img.size
    px = [round(v * 255) for v in img.pixels[:]]
    rows = []
    for y in reversed(range(h)):  # Blender's rows go up
        row = bytearray(px[y * w * 4:(y + 1) * w * 4])
        for x in range(w):
            edge = min(x, y, w - 1 - x, h - 1 - y)
            if fade and edge < 3:
                row[x * 4 + 3] = row[x * 4 + 3] * (edge + 1) // 4
        rows.append(b"\0" + bytes(row))

    def chunk(kind, data):
        return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))

    with open(path, "wb") as f:
        f.write(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 6, 0, 0, 0))
                + chunk(b"IDAT", zlib.compress(b"".join(rows), 9)) + chunk(b"IEND", b""))


def main():
    args = sys.argv[sys.argv.index("--") + 1:]
    out, samples = os.path.abspath(args[0]), int(args[1]) if len(args) > 1 else 512
    for name in args[2:] or PARTS:
        bpy.ops.wm.read_factory_settings(use_empty=True)
        w, h = PARTS[name]()
        stage(w, h, samples, name not in TILES)
        with tempfile.TemporaryDirectory() as tmp:
            raw = os.path.join(tmp, name + ".png")
            bpy.context.scene.render.filepath = raw
            bpy.ops.render.render(write_still=True)
            finish(raw, os.path.join(out, name + ".png"), name in SHADOWED)


main()
