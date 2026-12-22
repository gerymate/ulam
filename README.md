![Ulam-spiral](https://github.com/user-attachments/assets/d9914458-0f3f-48bb-87e4-1f77ab0deae1)
# ulam
Tinkering with Ulam's arrangement of natural numbers. Highlighting primes.

## build and run
*$ go build*

or just
    
*$ go run ulam.go*

## command line options
*$ ulam -h*

## examples

Run `go run ./internal/readme -write` from the repository root to refresh
these examples. Without `-write`, the command prints the updated README.
The README examples workflow saves it as the `readme-examples` artifact
and checks it against the committed file.

<!-- BEGIN generated examples -->
*$ go run ulam.go -start 41 -n 400 -hlm erase*
```
440     438 437 436 435 434     432     430 429 428 427 426 425 424 423 422
365 364 363 362 361 360     358 357 356 355 354     352 351 350     348     420
366 297 296 295 294     292 291 290 289 288 287 286 285 284     282     346
    298 237 236 235 234     232 231 230     228     226 225 224     280 345 418
368 299 238 185 184 183 182     180     178 177 176 175 174     222 279 344 417
369 300     186 141 140     138     136 135 134 133 132     172 221 278 343 416
370 301 240 187 142 105 104     102     100  99  98     130 171 220     342 415
371 302     188 143 106  77  76  75  74      72      96 129 170 219 276 341 414
372 303 242 189 144      78  57  56  55  54      70  95 128 169 218 275 340 413
    304 243 190 145 108      58  45  44      52  69  94     168 217 274 339 412
374 305 244     146      80      46      42  51  68  93 126     216 273 338 411
375 306 245 192 147 110  81  60      48  49  50      92 125 166 215 272     410
376     246     148 111  82      62  63  64  65  66  91 124 165 214     336
377 308 247 194     112      84  85  86  87  88      90 123 164 213 270 335 408
378 309 248 195 150     114 115 116 117 118 119 120 121 122     212     334 407
    310 249 196     152 153 154 155 156     158 159 160 161 162     268 333 406
380     250     198     200 201 202 203 204 205 206 207 208 209 210 267 332 405
381 312     252 253 254 255 256     258 259 260 261 262     264 265 266     404
382     314 315 316     318 319 320 321 322 323 324 325 326 327 328 329 330 403
    384 385 386 387 388     390 391 392 393 394 395 396     398 399 400     402
```

*$ go run ulam.go -hlm mark -m1 \( -m2 \) -n 23*
```
(17)  16   15   14  (13)
 18  ( 5)   4  ( 3)  12
(19)   6    1  ( 2) (11)
 20  ( 7)   8    9   10
 21   22  (23)
```

*$ go run ulam.go -hlm eraseothers -n 40*
```
37                31
   17          13
       5     3    29
   19        2 11
       7
         23
```
<!-- END generated examples -->
