# Chapter 1: variant key (spoilers)

Labels used in the check report.

- Order A: velocity updated, then position. Order B: position, then velocity.
  Order C: order A plus the -g*dt*dt/2 term in position.
- Floor 1: flip velocity when y <= 0, nothing else. Floor 2: set y = 0, then flip.
  Floor 3: set y = 0, velocity = abs. Floor 4: reflect position and velocity.
  Floor 5: flip only when moving down.

Cross-processor difference: Go may fuse x*y+z into one rounding on arm64 and does
not on default amd64. ch01/fusecheck forces both behaviours on arm64; with a fixed
tick the results differ by up to hundreds of pixels after ten seconds, because an
exact-zero floor contact goes one way or the other.

Run from reference/: go run ./ch01/sim (needs ch01/bin/v_*.json, run from ch01/),
ch01/lab, ch01/solution, ch01/headless.

## Full apex output, ten seconds (offset from drop height, framebuffer px)

```
h=810 vel-first/flip-only
   normal hits=22  n=22  -830 -824 -814 -837 -831 -814 -837 -831 ...
          last -124
   i0     hits=5   n=5   -1 -2 -3 -3 -5
   slow   hits=11  n=11  -107 -208 -307 -388 -812 -819 -826 -833 ...
          last -574
   60Hz   hits=5   n=5   -28 -56 -84 -111 -138
   120Hz  hits=5   n=5   -14 -28 -42 -56 -70
   60ms   hits=7   n=6   -105 -204 -295 -380 -457 -527
h=810 vel-first/clamp-flip
   normal hits=5   n=5   +1 -21 -28 -38 -38
   i0     hits=5   n=5   -1 -2 -3 -3 -4
   slow   hits=6   n=6   -95 -142 -222 -295 -314 -392
   60Hz   hits=5   n=5   -12 -12 -12 -12 -12
   120Hz  hits=5   n=5   -5 -5 -5 -5 -5
   60ms   hits=7   n=6   -72 -170 -262 -346 -423 -494
h=810 vel-first/clamp-abs
   normal hits=5   n=5   +1 -21 -28 -38 -38
   i0     hits=5   n=5   -1 -2 -3 -3 -4
   slow   hits=6   n=6   -95 -142 -222 -295 -314 -392
   60Hz   hits=5   n=5   -12 -12 -12 -12 -12
   120Hz  hits=5   n=5   -5 -5 -5 -5 -5
   60ms   hits=7   n=6   -72 -170 -262 -346 -423 -494
h=810 vel-first/mirror
   normal hits=5   n=5   +27 +14 +12 -8 +12
   i0     hits=5   n=5   -1 -1 -3 -3 -4
   slow   hits=5   n=5   -83 -101 -39 -98 +94
   60Hz   hits=5   n=5   +4 +0 +4 +0 +4
   120Hz  hits=5   n=5   +4 +0 +4 +0 +4
   60ms   hits=5   n=5   -38 +0 -38 +0 -38
h=810 vel-first/flip-if-falling
   normal hits=5   n=5   -25 -49 -74 -97 -119
   i0     hits=5   n=5   -1 -2 -3 -3 -5
   slow   hits=7   n=6   -107 -208 -307 -388 -471 -539
   60Hz   hits=5   n=5   -28 -56 -84 -111 -138
   120Hz  hits=5   n=5   -14 -28 -42 -56 -70
   60ms   hits=7   n=6   -105 -204 -295 -380 -457 -527
h=810 pos-first/flip-only
   normal hits=229 n=229 +25 -833 -826 +51 -828 -821 -845 -838 ...
          last -909
   i0     hits=29  n=29  -810 -810 -810 -810 -810 -810 -810 -810 ...
          last +5
   slow   hits=4   n=4   +116 +241 +372 +513
   60Hz   hits=5   n=4   +29 +58 +88 +119
   120Hz  hits=5   n=5   +14 +29 +44 +58 +73
   60ms   hits=5   n=4   +112 +232 +359 +492
h=810 pos-first/clamp-flip
   normal hits=5   n=4   +31 +80 +127 +159
   i0     hits=5   n=5   +2 +2 +4 +4 +6
   slow   hits=4   n=4   +127 +288 +482 +716
   60Hz   hits=5   n=4   +46 +105 +166 +230
   120Hz  hits=5   n=5   +24 +53 +82 +113 +143
   60ms   hits=5   n=4   +146 +266 +392 +526
h=810 pos-first/clamp-abs
   normal hits=5   n=4   +31 +80 +127 +159
   i0     hits=5   n=5   +2 +2 +4 +4 +6
   slow   hits=4   n=4   +127 +288 +482 +716
   60Hz   hits=5   n=4   +46 +105 +166 +230
   120Hz  hits=5   n=5   +24 +53 +82 +113 +143
   60ms   hits=5   n=4   +146 +266 +392 +526
h=810 pos-first/mirror
   normal hits=5   n=4   +37 +98 +129 +162
   i0     hits=5   n=5   +2 +3 +4 +5 +6
   slow   hits=4   n=4   +139 +313 +520 +765
   60Hz   hits=5   n=4   +62 +118 +184 +244
   120Hz  hits=5   n=5   +33 +58 +92 +118 +153
   60ms   hits=4   n=4   +180 +478 +714 +1069
h=810 pos-first/flip-if-falling
   normal hits=5   n=5   +25 +51 +77 +103 +129
   i0     hits=5   n=5   +1 +2 +3 +3 +5
   slow   hits=4   n=4   +116 +241 +372 +513
   60Hz   hits=5   n=4   +29 +58 +88 +119
   120Hz  hits=5   n=5   +14 +29 +44 +58 +73
   60ms   hits=5   n=4   +112 +232 +359 +492
h=810 half-term/flip-only
   normal hits=15  n=15  -817 -811 -0 -819 -813 -0 -0 -829 ...
          last -0
   i0     hits=5   n=5   -0 -0 -0 -0 -0
   slow   hits=5   n=5   -0 -0 -1 -1 -0
   60Hz   hits=5   n=5   +0 +0 +0 +0 +0
   120Hz  hits=5   n=5   +0 +0 +0 +0 +0
   60ms   hits=5   n=5   +0 +0 +0 +0 +0
h=810 half-term/clamp-flip
   normal hits=5   n=5   +13 +20 +42 +60 +61
   i0     hits=5   n=5   +0 +0 +0 +0 +1
   slow   hits=5   n=4   +71 +106 +169 +241
   60Hz   hits=5   n=5   +2 +2 +2 +2 +2
   120Hz  hits=5   n=5   +2 +2 +2 +2 +2
   60ms   hits=5   n=5   +90 +90 +90 +90 +90
h=810 half-term/clamp-abs
   normal hits=5   n=5   +13 +20 +42 +60 +61
   i0     hits=5   n=5   +0 +0 +0 +0 +1
   slow   hits=5   n=4   +71 +106 +169 +241
   60Hz   hits=5   n=5   +2 +2 +2 +2 +2
   120Hz  hits=5   n=5   +2 +2 +2 +2 +2
   60ms   hits=5   n=5   +90 +90 +90 +90 +90
h=810 half-term/mirror
   normal hits=5   n=4   +26 +72 +132 +169
   i0     hits=5   n=5   +0 +0 +0 +0 +1
   slow   hits=4   n=4   +143 +303 +528 +751
   60Hz   hits=5   n=5   +4 +58 +63 +117 +124
   120Hz  hits=5   n=5   +4 +29 +33 +58 +63
   60ms   hits=5   n=4   +180 +232 +426 +492
h=810 half-term/flip-if-falling
   normal hits=5   n=5   -0 -0 -0 -0 -0
   i0     hits=5   n=5   -0 -0 -0 -0 -0
   slow   hits=5   n=5   -0 -0 -1 -1 -0
   60Hz   hits=5   n=5   +0 +0 +0 +0 +0
   120Hz  hits=5   n=5   +0 +0 +0 +0 +0
   60ms   hits=5   n=5   +0 +0 +0 +0 +0
h=405 vel-first/flip-only
   normal hits=11  n=11  -413 -408 -18 -35 -52 -68 -84 -406 ...
          last -129
   i0     hits=7   n=7   -1 -2 -2 -3 -3 -4 -5
   slow   hits=36  n=36  -80 -144 -207 -260 -307 -345 -410 -417 ...
          last -647
   60Hz   hits=8   n=8   -20 -40 -58 -77 -95 -112 -130 -146
   120Hz  hits=560 n=560 -405 -405 -405 -406 -406 -406 -406 -406 ...
          last -475
   60ms   hits=57  n=57  -77 -148 -408 -415 -422 -429 -436 -443 ...
          last -788
h=405 vel-first/clamp-flip
   normal hits=8   n=7   -6 -21 -26 -40 -53 -55 -68
   i0     hits=7   n=7   -1 -1 -2 -3 -3 -4 -4
   slow   hits=10  n=9   -32 -77 -97 -163 -190 -225 -239 -245 ...
          last -261
   60Hz   hits=8   n=7   -15 -15 -15 -15 -15 -15 -15
   120Hz  hits=7   n=7   +0 +0 +0 +0 +0 +0 +0
   60ms   hits=25  n=25  -18 -89 -152 -208 -257 -300 -335 -363 ...
          last -405
h=405 vel-first/clamp-abs
   normal hits=8   n=7   -6 -21 -26 -40 -53 -55 -68
   i0     hits=7   n=7   -1 -1 -2 -3 -3 -4 -4
   slow   hits=10  n=9   -32 -77 -97 -163 -190 -225 -239 -245 ...
          last -261
   60Hz   hits=8   n=7   -15 -15 -15 -15 -15 -15 -15
   120Hz  hits=7   n=7   +0 +0 +0 +0 +0 +0 +0
   60ms   hits=25  n=25  -18 -89 -152 -208 -257 -300 -335 -363 ...
          last -405
h=405 vel-first/mirror
   normal hits=8   n=7   +6 -9 -20 -18 -28 -25 -21
   i0     hits=7   n=7   -1 -1 -2 -3 -3 -3 -4
   slow   hits=7   n=7   +17 +50 +127 +58 +2 +21 +8
   60Hz   hits=8   n=7   -10 +0 -10 +0 -10 +0 -10
   120Hz  hits=7   n=7   +10 +20 +31 +41 +52 +63 +74
   60ms   hits=7   n=7   +41 +0 +41 +0 +41 +0 +41
h=405 vel-first/flip-if-falling
   normal hits=8   n=8   -18 -35 -51 -68 -84 -99 -114 -129
   i0     hits=7   n=7   -1 -2 -2 -3 -3 -4 -5
   slow   hits=9   n=8   -80 -144 -207 -260 -307 -345 -377 -395
   60Hz   hits=8   n=8   -20 -40 -58 -77 -95 -112 -130 -146
   120Hz  hits=8   n=7   -10 -20 -30 -39 -49 -58 -68
   60ms   hits=32  n=32  -77 -148 -211 -260 -302 -338 -366 -387 ...
          last -562
h=405 pos-first/flip-only
   normal hits=8   n=7   +19 +36 +55 +74 +93 -408 +113
   i0     hits=10755 n=10754 -405 -405 -405 -405 -405 -405 -405 -405 ...
          last +5
   slow   hits=6   n=5   +88 +180 +282 +387 +505
   60Hz   hits=7   n=6   +20 +42 +63 +85 +108 +130
   120Hz  hits=7   n=7   +10 +21 +31 +42 +52 +63 +74
   60ms   hits=6   n=5   +84 +176 +274 +380 +492
h=405 pos-first/clamp-flip
   normal hits=7   n=6   +32 +59 +96 +123 +158 +181
   i0     hits=7   n=7   +2 +2 +3 +4 +4 +5 +5
   slow   hits=5   n=5   +126 +253 +426 +546 +684
   60Hz   hits=6   n=6   +26 +68 +112 +159 +208 +258
   120Hz  hits=7   n=6   +20 +41 +63 +84 +107 +130
   60ms   hits=6   n=5   +143 +235 +333 +439 +551
h=405 pos-first/clamp-abs
   normal hits=7   n=6   +32 +59 +96 +123 +158 +181
   i0     hits=7   n=7   +2 +2 +3 +4 +4 +5 +5
   slow   hits=5   n=5   +126 +253 +426 +546 +684
   60Hz   hits=6   n=6   +26 +68 +112 +159 +208 +258
   120Hz  hits=7   n=6   +20 +41 +63 +84 +107 +130
   60ms   hits=6   n=5   +143 +235 +333 +439 +551
h=405 pos-first/mirror
   normal hits=6   n=6   +45 +98 +119 +178 +211 +232
   i0     hits=7   n=7   +2 +2 +3 +4 +4 +5 +5
   slow   hits=5   n=4   +165 +440 +661 +971
   60Hz   hits=6   n=6   +30 +84 +118 +176 +214 +276
   120Hz  hits=7   n=6   +30 +42 +73 +85 +118 +130
   60ms   hits=5   n=5   +202 +366 +624 +844 +1159
h=405 pos-first/flip-if-falling
   normal hits=7   n=6   +19 +36 +55 +74 +93 +112
   i0     hits=7   n=7   +1 +2 +3 +3 +3 +5 +5
   slow   hits=6   n=5   +88 +180 +282 +387 +505
   60Hz   hits=7   n=6   +20 +42 +63 +85 +108 +130
   120Hz  hits=7   n=7   +10 +21 +31 +42 +52 +63 +74
   60ms   hits=6   n=5   +84 +176 +274 +380 +492
h=405 half-term/flip-only
   normal hits=22  n=22  -0 -409 -0 -412 -408 -0 -0 -0 ...
          last -0
   i0     hits=13  n=13  -405 -405 -405 -405 -0 -0 -405 -405 ...
          last -0
   slow   hits=7   n=7   -0 -0 -2 -0 -0 -0 -0
   60Hz   hits=7   n=7   +0 +0 +0 +0 +0 +0 +0
   120Hz  hits=7   n=7   +0 +0 +0 +0 +0 +0 +0
   60ms   hits=7   n=7   +0 +0 +0 +0 +0 +0 +0
h=405 half-term/clamp-flip
   normal hits=7   n=7   +2 +8 +22 +29 +31 +41 +52
   i0     hits=7   n=7   +0 +0 +0 +0 +1 +1 +1
   slow   hits=7   n=6   +6 +33 +90 +92 +112 +180
   60Hz   hits=7   n=7   +15 +15 +15 +15 +15 +15 +15
   120Hz  hits=7   n=7   +5 +5 +5 +5 +5 +5 +5
   60ms   hits=7   n=7   +20 +20 +20 +20 +20 +20 +20
h=405 half-term/clamp-abs
   normal hits=7   n=7   +2 +8 +22 +29 +31 +41 +52
   i0     hits=7   n=7   +0 +0 +0 +0 +1 +1 +1
   slow   hits=7   n=6   +6 +33 +90 +92 +112 +180
   60Hz   hits=7   n=7   +15 +15 +15 +15 +15 +15 +15
   120Hz  hits=7   n=7   +5 +5 +5 +5 +5 +5 +5
   60ms   hits=7   n=7   +20 +20 +20 +20 +20 +20 +20
h=405 half-term/mirror
   normal hits=7   n=7   +5 +11 +34 +65 +80 +89 +101
   i0     hits=7   n=7   +0 +1 +1 +1 +1 +1 +2
   slow   hits=6   n=6   +12 +54 +125 +246 +317 +413
   60Hz   hits=7   n=6   +30 +42 +73 +85 +118 +130
   120Hz  hits=7   n=7   +10 +20 +31 +41 +52 +63 +74
   60ms   hits=6   n=5   +41 +162 +217 +352 +420
h=405 half-term/flip-if-falling
   normal hits=7   n=7   -0 -0 -0 -0 -0 -0 -0
   i0     hits=7   n=7   -0 -0 -0 -0 -0 -0 -0
   slow   hits=7   n=7   -0 -0 -2 -0 -0 -0 -0
   60Hz   hits=7   n=7   +0 +0 +0 +0 +0 +0 +0
   120Hz  hits=7   n=7   +0 +0 +0 +0 +0 +0 +0
   60ms   hits=7   n=7   +0 +0 +0 +0 +0 +0 +0
```

## Fixed step, sixty seconds
```
h=810 vel-first/flip-only
   60Hz   hits=749 n=749 -28 -56 -84 -111 -138 -164 -189 -214 ...
          last -1172
   120Hz  hits=38  n=37  -14 -28 -42 -56 -70 -84 -97 -110 ...
          last -444
h=810 vel-first/clamp-flip
   60Hz   hits=32  n=31  -12 -12 -12 -12 -12 -12 -12 -12 ...
          last -12
   120Hz  hits=32  n=31  -5 -5 -5 -5 -5 -5 -5 -5 ...
          last -5
h=810 vel-first/clamp-abs
   60Hz   hits=32  n=31  -12 -12 -12 -12 -12 -12 -12 -12 ...
          last -12
   120Hz  hits=32  n=31  -5 -5 -5 -5 -5 -5 -5 -5 ...
          last -5
h=810 vel-first/mirror
   60Hz   hits=32  n=31  +4 +0 +4 +0 +4 +0 +4 +0 ...
          last +4
   120Hz  hits=32  n=31  +4 +0 +4 +0 +4 +0 +4 +0 ...
          last +4
h=810 vel-first/flip-if-falling
   60Hz   hits=55  n=54  -28 -56 -84 -111 -138 -164 -189 -214 ...
          last -809
   120Hz  hits=38  n=37  -14 -28 -42 -56 -70 -84 -97 -110 ...
          last -444
h=810 pos-first/flip-only
   60Hz   hits=26  n=25  +29 +58 +88 +119 +150 +182 +214 +246 ...
          last +875
   120Hz  hits=28  n=28  +14 +29 +44 +58 +73 +88 +103 +118 ...
          last +450
h=810 pos-first/clamp-flip
   60Hz   hits=23  n=22  +46 +105 +166 +230 +296 +363 +432 +504 ...
          last +1715
   120Hz  hits=26  n=25  +24 +53 +82 +113 +143 +174 +206 +238 ...
          last +861
h=810 pos-first/clamp-abs
   60Hz   hits=23  n=22  +46 +105 +166 +230 +296 +363 +432 +504 ...
          last +1715
   120Hz  hits=26  n=25  +24 +53 +82 +113 +143 +174 +206 +238 ...
          last +861
h=810 pos-first/mirror
   60Hz   hits=23  n=22  +62 +118 +184 +244 +314 +378 +452 +520 ...
          last +1738
   120Hz  hits=26  n=25  +33 +58 +92 +118 +153 +180 +216 +244 ...
          last +873
h=810 pos-first/flip-if-falling
   60Hz   hits=26  n=25  +29 +58 +88 +119 +150 +182 +214 +246 ...
          last +875
   120Hz  hits=28  n=28  +14 +29 +44 +58 +73 +88 +103 +118 ...
          last +450
h=810 half-term/flip-only
   60Hz   hits=32  n=31  +0 +0 +0 +0 +0 +0 +0 +0 ...
          last +0
   120Hz  hits=32  n=31  +0 +0 +0 +0 +0 +0 +0 +0 ...
          last +0
h=810 half-term/clamp-flip
   60Hz   hits=32  n=31  +2 +2 +2 +2 +2 +2 +2 +2 ...
          last +2
   120Hz  hits=32  n=31  +2 +2 +2 +2 +2 +2 +2 +2 ...
          last +2
h=810 half-term/clamp-abs
   60Hz   hits=32  n=31  +2 +2 +2 +2 +2 +2 +2 +2 ...
          last +2
   120Hz  hits=32  n=31  +2 +2 +2 +2 +2 +2 +2 +2 ...
          last +2
h=810 half-term/mirror
   60Hz   hits=26  n=25  +4 +58 +63 +117 +124 +178 +186 +242 ...
          last +838
   120Hz  hits=28  n=28  +4 +29 +33 +58 +63 +87 +93 +118 ...
          last +446
h=810 half-term/flip-if-falling
   60Hz   hits=32  n=31  +0 +0 +0 +0 +0 +0 +0 +0 ...
          last +0
   120Hz  hits=32  n=31  +0 +0 +0 +0 +0 +0 +0 +0 ...
          last +0
h=405 vel-first/flip-only
   60Hz   hits=1071 n=1070 -20 -40 -58 -77 -95 -112 -130 -146 ...
          last -925
   120Hz  hits=3561 n=3560 -405 -405 -405 -406 -406 -406 -406 -406 ...
          last -850
h=405 vel-first/clamp-flip
   60Hz   hits=45  n=45  -15 -15 -15 -15 -15 -15 -15 -15 ...
          last -15
   120Hz  hits=44  n=44  +0 +0 +0 +0 +0 +0 +0 +0 ...
          last +0
h=405 vel-first/clamp-abs
   60Hz   hits=45  n=45  -15 -15 -15 -15 -15 -15 -15 -15 ...
          last -15
   120Hz  hits=44  n=44  +0 +0 +0 +0 +0 +0 +0 +0 ...
          last +0
h=405 vel-first/mirror
   60Hz   hits=45  n=45  -10 +0 -10 +0 -10 +0 -10 +0 ...
          last -10
   120Hz  hits=36  n=36  +10 +20 +31 +41 +52 +63 +74 +84 ...
          last +443
h=405 vel-first/flip-if-falling
   60Hz   hits=38  n=37  -20 -40 -58 -77 -95 -112 -130 -146 ...
          last -404
   120Hz  hits=79  n=78  -10 -20 -30 -39 -49 -58 -68 -77 ...
          last -405
h=405 pos-first/flip-only
   60Hz   hits=32  n=31  +20 +42 +63 +85 +108 +130 +154 +178 ...
          last +868
   120Hz  hits=36  n=36  +10 +21 +31 +42 +52 +63 +74 +86 ...
          last +448
h=405 pos-first/clamp-flip
   60Hz   hits=27  n=26  +26 +68 +112 +159 +208 +258 +310 +365 ...
          last +1688
   120Hz  hits=32  n=31  +20 +41 +63 +84 +107 +130 +153 +177 ...
          last +864
h=405 pos-first/clamp-abs
   60Hz   hits=27  n=26  +26 +68 +112 +159 +208 +258 +310 +365 ...
          last +1688
   120Hz  hits=32  n=31  +20 +41 +63 +84 +107 +130 +153 +177 ...
          last +864
h=405 pos-first/mirror
   60Hz   hits=27  n=26  +30 +84 +118 +176 +214 +276 +318 +384 ...
          last +1716
   120Hz  hits=32  n=31  +30 +42 +73 +85 +118 +130 +164 +178 ...
          last +878
h=405 pos-first/flip-if-falling
   60Hz   hits=32  n=31  +20 +42 +63 +85 +108 +130 +154 +178 ...
          last +868
   120Hz  hits=36  n=36  +10 +21 +31 +42 +52 +63 +74 +86 ...
          last +448
h=405 half-term/flip-only
   60Hz   hits=44  n=43  +0 +0 +0 +0 +0 +0 +0 +0 ...
          last +0
   120Hz  hits=44  n=44  +0 +0 +0 +0 +0 +0 +0 +0 ...
          last +0
h=405 half-term/clamp-flip
   60Hz   hits=44  n=43  +15 +15 +15 +15 +15 +15 +15 +15 ...
          last +15
   120Hz  hits=44  n=44  +5 +5 +5 +5 +5 +5 +5 +5 ...
          last +5
h=405 half-term/clamp-abs
   60Hz   hits=44  n=43  +15 +15 +15 +15 +15 +15 +15 +15 ...
          last +15
   120Hz  hits=44  n=44  +5 +5 +5 +5 +5 +5 +5 +5 ...
          last +5
h=405 half-term/mirror
   60Hz   hits=32  n=31  +30 +42 +73 +85 +118 +130 +164 +178 ...
          last +878
   120Hz  hits=36  n=36  +10 +20 +31 +41 +52 +63 +74 +84 ...
          last +443
h=405 half-term/flip-if-falling
   60Hz   hits=44  n=43  +0 +0 +0 +0 +0 +0 +0 +0 ...
          last +0
   120Hz  hits=44  n=44  +0 +0 +0 +0 +0 +0 +0 +0 ...
          last +0
```
