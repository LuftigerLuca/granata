# Test demos

The starts of two real CS2 demos, for the tests of the parser (`backend/internal/demofile`) and the demo upload (`frontend/e2e/demos.spec.ts`).

| File | Content | Made from |
|---|---|---|
| `inferno.dem.gz` | a smoke, an HE grenade and a molotov on Inferno, one whole round with a plant and the start of the second | `s2/arsham_infernocs2_1stSept23.dem` |
| `ancient-warmup.dem.gz` | four throws in the warmup on Ancient | `s2/cs2_valve_mm_8thAug23_ancient.dem` |

They were cut after 3 MB and 1 MB, without the animation data (commands 16 and 18) and all full packets but the first, and got an end mark (three zero bytes). That is a valid demo, because it is a list of frames: command, tick and size as varints, then the data.

The originals are in `s2.7z` of [markus-wa/cs-demos-2](https://gitlab.com/markus-wa/cs-demos-2) under this license:

> MIT License
> 
> Copyright (c) 2017-2021 Markus Walther
> 
> Permission is hereby granted, free of charge, to any person obtaining a copy
> of this software and associated documentation files (the "Software"), to deal
> in the Software without restriction, including without limitation the rights
> to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
> copies of the Software, and to permit persons to whom the Software is
> furnished to do so, subject to the following conditions:
> 
> The above copyright notice and this permission notice shall be included in all
> copies or substantial portions of the Software.
> 
> THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
> IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
> FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
> AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
> LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
> OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
> SOFTWARE.
