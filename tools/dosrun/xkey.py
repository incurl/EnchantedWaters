# Send a key to an X display using Xlib through ctypes.
import ctypes, sys, time
x11 = ctypes.CDLL("libX11.so.6")
xtst = ctypes.CDLL("libXtst.so.6")
x11.XOpenDisplay.restype = ctypes.c_void_p
x11.XOpenDisplay.argtypes = [ctypes.c_char_p]
x11.XStringToKeysym.restype = ctypes.c_ulong
x11.XStringToKeysym.argtypes = [ctypes.c_char_p]
x11.XKeysymToKeycode.restype = ctypes.c_ubyte
x11.XKeysymToKeycode.argtypes = [ctypes.c_void_p, ctypes.c_ulong]
xtst.XTestFakeKeyEvent.argtypes = [ctypes.c_void_p, ctypes.c_uint, ctypes.c_int, ctypes.c_ulong]
dpy = x11.XOpenDisplay(sys.argv[1].encode())
if not dpy:
    print("cannot open the display"); sys.exit(1)
mods = sys.argv[2].split(',') if len(sys.argv)>2 and sys.argv[2] else []
key = sys.argv[3] if len(sys.argv)>3 else 'Pause'
codes=[]
for m in mods:
    codes.append(x11.XKeysymToKeycode(dpy, x11.XStringToKeysym(m.encode())))
codes.append(x11.XKeysymToKeycode(dpy, x11.XStringToKeysym(key.encode())))
for c in codes:
    xtst.XTestFakeKeyEvent(dpy, c, 1, 0)
time.sleep(0.05)
for c in reversed(codes):
    xtst.XTestFakeKeyEvent(dpy, c, 0, 0)
x11.XFlush(dpy)
print("sent", mods, key)
