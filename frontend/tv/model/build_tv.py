"""Builds an original late-80s wood console TV in Blender 5.x.

In Blender: Scripting tab, Open this file, Run Script. It replaces everything
in the open scene. Or from a terminal:

    blender -b --factory-startup -P build_tv.py -- OUT_DIR [WIDTH] [SAMPLES]

which saves tv.blend and tv-frame.png in OUT_DIR. The picture tube is a
holdout, so the PNG has a transparent hole where the game goes, and a
transparent background. 1 unit is about 13 cm. X is right, Z is up, and the
set faces -Y.
"""
import math
import os
import sys

import bpy
from mathutils import Vector

# ---- Proportions: change these and run again -------------------------------
WIDTH = 8.4          # the cabinet
DEPTH = 3.6
SCREEN_W = 4.80      # the visible glass; 4:3
SCREEN_H = 3.60
CORNER = 0.30        # radius of the glass's corners
BOW = 0.035          # how far the glass's edges bulge
BEZEL = 0.26         # the black surround, each side of the glass
STRIP_W = 0.74       # the metal control strip
CHANNEL = "03"       # the display; "" leaves it dark
# ----------------------------------------------------------------------------

BODY_H = SCREEN_H + 2 * BEZEL
SPEAKER_W = (WIDTH - 0.10 - (SCREEN_W + 2 * BEZEL) - STRIP_W) / 2
PLINTH_H, TOE_H, SLAB_H, TOP_H = 0.72, 0.17, 0.27, 0.30
BODY_Z = PLINTH_H + TOE_H + SLAB_H
SCREEN_X = -WIDTH / 2 + 0.05 + SPEAKER_W + BEZEL + SCREEN_W / 2
SCREEN_Z = BODY_Z + BODY_H / 2
STRIP_X = SCREEN_X + SCREEN_W / 2 + BEZEL + STRIP_W / 2


# ---- Materials -------------------------------------------------------------
def material(name, color=(0.5, 0.5, 0.5), rough=0.5, metal=0.0, coat=0.0):
    m = bpy.data.materials.new(name)
    m.use_nodes = True  # goes away in Blender 6, where it is always on
    m.diffuse_color = (*color, 1)
    b = next(n for n in m.node_tree.nodes if n.type == "BSDF_PRINCIPLED")
    b.inputs["Base Color"].default_value = (*color, 1)
    b.inputs["Roughness"].default_value = rough
    b.inputs["Metallic"].default_value = metal
    b.inputs["Coat Weight"].default_value = coat
    b.inputs["Coat Roughness"].default_value = 0.25
    return m, m.node_tree, b


def noise(nt, stretch, scale, detail=6.0, distortion=0.0):
    """A noise texture stretched along the object's axes; returns its factor."""
    coord = nt.nodes.new("ShaderNodeTexCoord")
    mapping = nt.nodes.new("ShaderNodeMapping")
    mapping.inputs["Scale"].default_value = stretch
    n = nt.nodes.new("ShaderNodeTexNoise")
    n.inputs["Scale"].default_value = scale
    n.inputs["Detail"].default_value = detail
    n.inputs["Distortion"].default_value = distortion
    nt.links.new(coord.outputs["Object"], mapping.inputs["Vector"])
    nt.links.new(mapping.outputs[0], n.inputs["Vector"])
    return n.outputs[0]


def ramp(nt, fac, stops):
    r = nt.nodes.new("ShaderNodeValToRGB")
    els = r.color_ramp.elements
    while len(els) < len(stops):
        els.new(0.5)
    for el, (pos, col) in zip(els, stops):
        el.position, el.color = pos, (*col, 1)
    nt.links.new(fac, r.inputs[0])
    return r.outputs[0]


def bump(nt, bsdf, height, strength, distance=0.02):
    b = nt.nodes.new("ShaderNodeBump")
    b.inputs["Strength"].default_value = strength
    b.inputs["Distance"].default_value = distance
    nt.links.new(height, b.inputs["Height"])
    nt.links.new(b.outputs[0], bsdf.inputs["Normal"])


def make_materials():
    mats = {}
    wood, nt, b = material("Wood", (0.16, 0.05, 0.02), 0.38, coat=0.35)
    grain = noise(nt, (0.55, 7.0, 13.0), 1.7, 14, 0.25)
    nt.links.new(ramp(nt, grain, [
        (0.28, (0.050, 0.013, 0.006)), (0.45, (0.130, 0.035, 0.013)),
        (0.56, (0.200, 0.058, 0.020)), (0.74, (0.300, 0.100, 0.036)),
    ]), b.inputs["Base Color"])
    bump(nt, b, noise(nt, (1.2, 26, 40), 4, 6), 0.16)
    mats["wood"] = wood

    black, nt, b = material("Black plastic", (0.026, 0.024, 0.023), 0.45)
    bump(nt, b, noise(nt, (1, 1, 1), 90, 2), 0.10, 0.01)
    mats["black"] = black

    cloth, nt, b = material("Speaker cloth", (0.022, 0.017, 0.013), 0.95)
    weave = noise(nt, (1, 1, 1), 55, 2)
    nt.links.new(ramp(nt, weave, [(0.35, (0.020, 0.015, 0.011)), (0.7, (0.095, 0.072, 0.052))]),
                 b.inputs["Base Color"])
    bump(nt, b, weave, 0.6)
    mats["cloth"] = cloth

    metal, nt, b = material("Brushed metal", (0.50, 0.49, 0.47), 0.42, metal=0.55)
    brush = noise(nt, (60, 60, 0.6), 3, 4)
    nt.links.new(ramp(nt, brush, [(0.3, (0.36, 0.35, 0.33)), (0.7, (0.58, 0.57, 0.54))]),
                 b.inputs["Base Color"])
    bump(nt, b, brush, 0.08, 0.01)
    mats["metal"] = metal

    mats["knob"] = material("Knob", (0.62, 0.61, 0.58), 0.24, metal=1.0)[0]
    mats["window"] = material("Display window", (0.006, 0.003, 0.003), 0.08, coat=1.0)[0]
    mats["ink"] = material("Label ink", (0.03, 0.03, 0.03), 0.6)[0]

    led, _, b = material("LED", (0.9, 0.08, 0.02), 0.4)
    b.inputs["Emission Color"].default_value = (1.0, 0.035, 0.008, 1)
    b.inputs["Emission Strength"].default_value = 1.6
    mats["led"] = led

    # The tube cuts a transparent hole in the render.
    hole = bpy.data.materials.new("Picture (holdout)")
    hole.use_nodes = True
    hole.diffuse_color = (0.02, 0.03, 0.03, 1)
    nt = hole.node_tree
    nt.nodes.clear()
    out, hold = nt.nodes.new("ShaderNodeOutputMaterial"), nt.nodes.new("ShaderNodeHoldout")
    nt.links.new(hold.outputs[0], out.inputs["Surface"])
    mats["hole"] = hole
    return mats


# ---- Shapes ----------------------------------------------------------------
def add(name, verts, faces, mat, bevel=0.0, smooth=False):
    me = bpy.data.meshes.new(name)
    me.from_pydata(verts, [], faces)
    me.validate()
    ob = bpy.data.objects.new(name, me)
    bpy.context.collection.objects.link(ob)
    me.materials.append(mat)
    if bevel:
        mod = ob.modifiers.new("Bevel", "BEVEL")
        mod.width, mod.segments = bevel, 4
        mod.limit_method = "ANGLE"
    if smooth or bevel:
        me.shade_smooth()
        me.set_sharp_from_angle(angle=math.radians(35))
    return ob


def box(name, x0, x1, y0, y1, z0, z1, mat, bevel=0.0, taper=0.0):
    """A box. taper draws the top edge in by that much, for the plinth."""
    t = taper
    v = [(x0, y0, z0), (x1, y0, z0), (x1, y1, z0), (x0, y1, z0),
         (x0 + t, y0 + t, z1), (x1 - t, y0 + t, z1), (x1 - t, y1, z1), (x0 + t, y1, z1)]
    f = [(3, 2, 1, 0), (4, 5, 6, 7), (0, 1, 5, 4), (1, 2, 6, 5), (2, 3, 7, 6), (3, 0, 4, 7)]
    ob = add(name, v, f, mat, bevel)
    # Each box's origin is its own middle, so no two show the same grain.
    c = Vector(((x0 + x1) / 2, (y0 + y1) / 2, (z0 + z1) / 2))
    for vert in ob.data.vertices:
        vert.co -= c
    ob.location = c
    return ob


def cylinder(name, x, y0, y1, z, r, mat, bevel=0.02, n=64):
    v, f = [], []
    for y in (y0, y1):
        v += [(x + r * math.cos(2 * math.pi * i / n), y, z + r * math.sin(2 * math.pi * i / n)) for i in range(n)]
    f = [(i, (i + 1) % n, n + (i + 1) % n, n + i) for i in range(n)]
    f += [tuple(reversed(range(n))), tuple(range(n, 2 * n))]
    return add(name, v, f, mat, bevel)


def outline(hw, hh, r, bow, y, side=16, arc=12):
    """A rounded rectangle round the glass's middle, its edges bowed out."""
    pts = []
    corners = [(1, 1, 0), (-1, 1, 90), (-1, -1, 180), (1, -1, 270)]
    for k, (sx, sz, a0) in enumerate(corners):
        for i in range(arc + 1):
            a = math.radians(a0 + 90 * i / arc)
            pts.append((sx * (hw - r) + r * math.cos(a), sz * (hh - r) + r * math.sin(a)))
        nx, nz, na = corners[(k + 1) % 4]
        a = math.radians(na)
        end = (nx * (hw - r) + r * math.cos(a), nz * (hh - r) + r * math.sin(a))
        start = pts[-1]
        for i in range(1, side):
            t = i / side
            pts.append((start[0] + (end[0] - start[0]) * t, start[1] + (end[1] - start[1]) * t))
    out = []
    for px, pz in pts:
        out.append((SCREEN_X + px + bow * (px / hw) * (1 - (pz / hh) ** 2), y,
                    SCREEN_Z + pz + bow * (pz / hh) * (1 - (px / hw) ** 2)))
    return out


def bezel(mat):
    hw, hh = SCREEN_W / 2, SCREEN_H / 2
    loops = [
        outline(hw + BEZEL - 0.015, hh + BEZEL - 0.015, 0.03, 0, 0.30),
        outline(hw + BEZEL - 0.015, hh + BEZEL - 0.015, 0.03, 0, 0.02),
        outline(hw + BEZEL - 0.035, hh + BEZEL - 0.035, 0.03, 0, 0.00),
        outline(hw + 0.135, hh + 0.135, CORNER + 0.06, BOW * 0.5, 0.00),
        outline(hw + 0.115, hh + 0.115, CORNER + 0.05, BOW * 0.6, 0.025),
        outline(hw + 0.012, hh + 0.012, CORNER, BOW, 0.26),
        outline(hw, hh, CORNER, BOW, 0.29),
        outline(hw, hh, CORNER, BOW, 0.55),
    ]
    n = len(loops[0])
    v = [p for loop in loops for p in loop]
    f = [(a * n + i, a * n + (i + 1) % n, (a + 1) * n + (i + 1) % n, (a + 1) * n + i)
         for a in range(len(loops) - 1) for i in range(n)]
    add("Bezel", v, f, mat, smooth=True)


def tube(mat):
    n, v, f = 32, [], []
    for j in range(n + 1):
        for i in range(n + 1):
            u, w = 2 * i / n - 1, 2 * j / n - 1
            v.append((SCREEN_X + u * (SCREEN_W / 2 + 0.1), 0.46 - 0.12 * (1 - (u * u + w * w) / 2),
                      SCREEN_Z + w * (SCREEN_H / 2 + 0.1)))
    f = [(j * (n + 1) + i, j * (n + 1) + i + 1, (j + 1) * (n + 1) + i + 1, (j + 1) * (n + 1) + i)
         for j in range(n) for i in range(n)]
    add("Picture tube", v, f, mat, smooth=True)


def speaker(name, x0, x1, m):
    z0, z1 = BODY_Z + 0.03, BODY_Z + BODY_H - 0.03
    box(name + " cloth", x0 + 0.02, x1 - 0.02, 0.06, 0.4, z0, z1, m["cloth"])
    for part, a in (("left", (x0 + 0.02, x0 + 0.09, z0, z1)), ("right", (x1 - 0.09, x1 - 0.02, z0, z1)),
                    ("bottom", (x0 + 0.02, x1 - 0.02, z0, z0 + 0.08)), ("top", (x0 + 0.02, x1 - 0.02, z1 - 0.08, z1))):
        box(f"{name} frame {part}", a[0], a[1], -0.02, 0.2, a[2], a[3], m["black"], 0.015)
    count = 9
    gap = (x1 - x0 - 0.18) / count
    for i in range(1, count):
        x = x0 + 0.09 + gap * i
        box(f"{name} rib {i}", x - 0.022, x + 0.022, -0.005, 0.1, z0 + 0.07, z1 - 0.07, m["black"], 0.01)


SEGMENTS = {"0": "abcdef", "1": "bc", "2": "abged", "3": "abgcd", "4": "fgbc", "5": "afgcd",
            "6": "afgedc", "7": "abc", "8": "abcdefg", "9": "abcdfg"}


def digit(ch, x, z, m, w=0.10, h=0.20, t=0.022):
    at = {"a": (0, h / 2, 1), "g": (0, 0, 1), "d": (0, -h / 2, 1), "f": (-w / 2, h / 4, 0),
          "b": (w / 2, h / 4, 0), "e": (-w / 2, -h / 4, 0), "c": (w / 2, -h / 4, 0)}
    for s in SEGMENTS[ch]:
        dx, dz, flat = at[s]
        a, b = (w / 2 - t * 0.6, t / 2) if flat else (t / 2, h / 4 - t * 0.6)
        box("Channel " + s, x + dx - a, x + dx + a, -0.034, -0.03, z + dz - b, z + dz + b, m["led"])


def controls(m):
    x, z1 = STRIP_X, BODY_Z + BODY_H - 0.03
    half = STRIP_W / 2 - 0.02
    box("Control strip", x - half, x + half, -0.02, 0.3, BODY_Z + 0.03, z1, m["metal"], 0.012)
    box("Display", x - half + 0.07, x + half - 0.07, -0.03, 0.1, z1 - 0.62, z1 - 0.16, m["window"], 0.02)
    for i, ch in enumerate(CHANNEL):
        digit(ch, x + (i - (len(CHANNEL) - 1) / 2) * 0.17, z1 - 0.39, m)
    for i, z in enumerate((z1 - 1.05, z1 - 1.68)):
        cylinder(f"Knob {i + 1} skirt", x, -0.05, 0.05, z, 0.235, m["black"], 0.012)
        cylinder(f"Knob {i + 1}", x, -0.24, 0.0, z, 0.185, m["knob"], 0.03)
        a = math.radians((60, 125)[i])
        for k in range(4):  # a pointer on the knob's face
            r = 0.05 + k * 0.03
            cylinder(f"Knob {i + 1} pointer", x + r * math.cos(a), -0.243, -0.2, z + r * math.sin(a), 0.014, m["ink"], 0, 16)
        for k in range(11):  # a scale round it
            a = math.radians(-50 + 28 * k)
            cylinder(f"Knob {i + 1} scale", x + 0.285 * math.cos(a), -0.024, 0, z + 0.285 * math.sin(a), 0.009, m["ink"], 0, 12)
    for r in range(4):
        for c in range(2):
            bx, bz = x + (c - 0.5) * 0.27, z1 - 2.22 - r * 0.17
            box("Button", bx - 0.095, bx + 0.095, -0.055, 0.05, bz - 0.045, bz + 0.045, m["black"], 0.012)
    z = BODY_Z + 0.95
    box("Door seam", x - half, x + half, -0.022, 0, z - 0.006, z + 0.006, m["ink"])
    box("Door pull", x - 0.12, x + 0.12, -0.028, 0, z - 0.13, z - 0.09, m["ink"], 0.01)
    cylinder("Power lamp", x, -0.035, 0, BODY_Z + 0.25, 0.03, m["led"], 0.008, 32)


def cabinet(m):
    w = WIDTH / 2
    box("Plinth", -w + 0.02, w - 0.02, -0.16, DEPTH - 0.2, 0, PLINTH_H * 0.55, m["wood"], 0.05)
    box("Plinth top", -w + 0.02, w - 0.02, -0.16, DEPTH - 0.2, PLINTH_H * 0.55, PLINTH_H, m["wood"], 0.03, taper=0.26)
    box("Toe kick", -w + 0.42, w - 0.42, 0.25, DEPTH - 0.4, PLINTH_H, PLINTH_H + TOE_H, m["black"])
    box("Bottom slab", -w + 0.05, w - 0.05, -0.12, DEPTH, BODY_Z - SLAB_H, BODY_Z, m["wood"], 0.06)
    box("Body", -w + 0.06, w - 0.06, 0.60, DEPTH - 0.05, BODY_Z, BODY_Z + BODY_H, m["black"], 0.03)
    for name, x0, x1 in (("Left side", -w + 0.02, -w + 0.06), ("Right side", w - 0.06, w - 0.02)):
        box(name, x0, x1, 0.0, DEPTH - 0.05, BODY_Z, BODY_Z + BODY_H, m["wood"], 0.01)
    # Behind the seams between panels, so nothing shows through them.
    left, right = SCREEN_X - SCREEN_W / 2 - 0.12, SCREEN_X + SCREEN_W / 2 + 0.12
    box("Backing left", -w + 0.06, left, 0.31, 0.62, BODY_Z, BODY_Z + BODY_H, m["black"])
    box("Backing right", right, w - 0.06, 0.31, 0.62, BODY_Z, BODY_Z + BODY_H, m["black"])
    top = BODY_Z + BODY_H
    box("Top", -w, w, -0.14, DEPTH, top, top + TOP_H, m["wood"], 0.07)


# ---- Light, camera, render --------------------------------------------------
def area(name, at, target, size, power, color):
    light = bpy.data.lights.new(name, "AREA")
    light.shape, light.size, light.size_y = "RECTANGLE", size[0], size[1]
    light.energy, light.color = power, color
    ob = bpy.data.objects.new(name, light)
    bpy.context.collection.objects.link(ob)
    ob.location = at
    ob.rotation_euler = (Vector(target) - Vector(at)).to_track_quat("-Z", "Y").to_euler()


def stage(width, samples):
    sc = bpy.context.scene
    total = BODY_Z + BODY_H + TOP_H
    mid = (0, 0, total / 2)
    area("Lamp (warm key)", (-6, -8, 10), mid, (4, 4), 1500, (1.0, 0.82, 0.62))
    area("Window (cool fill)", (9, -8, 5), mid, (5, 6), 620, (0.62, 0.76, 1.0))
    area("Top edge", (0, 2.5, 11), (0, 0, total), (9, 2), 260, (1.0, 0.9, 0.78))

    world = bpy.data.worlds.new("Room")
    sc.world = world
    world.use_nodes = True
    bg = next((n for n in world.node_tree.nodes if n.type == "BACKGROUND"), None)
    if bg:
        bg.inputs[0].default_value = (0.05, 0.055, 0.065, 1)
        bg.inputs[1].default_value = 0.6

    # Level and square on, so the hole stays a true rectangle. The lens shift
    # frames the whole set without tilting the camera.
    cam = bpy.data.cameras.new("Camera")
    ob = bpy.data.objects.new("Camera", cam)
    sc.collection.objects.link(ob)
    sc.camera = ob
    distance, view_w = 24.0, WIDTH + 0.35
    aspect = (total + 0.30) / view_w
    eye = SCREEN_Z + 1.2
    ob.location, ob.rotation_euler = (0, -distance, eye), (math.pi / 2, 0, 0)
    cam.sensor_width = 36
    cam.lens = 36 * distance / view_w
    cam.shift_y = (total / 2 - eye) / view_w
    cam.clip_end = 200

    r = sc.render
    r.engine = "CYCLES"
    r.film_transparent = True
    r.resolution_x, r.resolution_y = width, round(width * aspect)
    r.resolution_percentage = 100
    r.image_settings.file_format = "PNG"
    r.image_settings.color_mode = "RGBA"
    r.use_stamp_filename = False  # or the PNG names a folder on this computer
    sc.cycles.samples = samples
    sc.cycles.use_denoising = True
    prefs = bpy.context.preferences.addons["cycles"].preferences
    for kind in ("OPTIX", "CUDA", "HIP", "ONEAPI"):
        try:
            prefs.compute_device_type = kind
            prefs.get_devices()
        except TypeError:
            continue
        gpus = [d for d in prefs.devices if d.type == kind]
        if gpus:
            for d in prefs.devices:
                d.use = d.type == kind
            sc.cycles.device = "GPU"
            print("Rendering on", gpus[0].name)
            break


def main():
    args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
    width = int(args[1]) if len(args) > 1 else 2560
    samples = int(args[2]) if len(args) > 2 else 256

    for ob in list(bpy.data.objects):
        bpy.data.objects.remove(ob)
    for blocks in (bpy.data.meshes, bpy.data.materials, bpy.data.lights, bpy.data.cameras):
        for b in list(blocks):
            blocks.remove(b)

    m = make_materials()
    cabinet(m)
    speaker("Left speaker", -WIDTH / 2 + 0.05, -WIDTH / 2 + 0.05 + SPEAKER_W, m)
    speaker("Right speaker", WIDTH / 2 - 0.05 - SPEAKER_W, WIDTH / 2 - 0.05, m)
    bezel(m["black"])
    tube(m["hole"])
    controls(m)
    stage(width, samples)

    if args:
        out = os.path.abspath(args[0])
        bpy.ops.wm.save_as_mainfile(filepath=os.path.join(out, "tv.blend"))
        bpy.context.scene.render.filepath = os.path.join(out, "tv-frame.png")
        bpy.ops.render.render(write_still=True)


main()
