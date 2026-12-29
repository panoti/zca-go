# Third-party code

## zca-js

zca-go is a port of [zca-js](https://github.com/RFS-ADRENO/zca-js). The recordings in `upstream/golden/` are made by running it.

```text
MIT License

Copyright (c) 2024 - 2025 RFS-ADRENO, truong9c2208, JustKemForFun

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

```

## mautrix-zalo by kud3n013, and ctdozlite

The decryption in `internal/msgsync/crypto.go` is ported from [mautrix-zalo](https://github.com/kud3n013/mautrix-zalo), whose
code is a port of [ctdozlite](https://github.com/ctdoteam1110/ctdozlite). Both are under the Apache License 2.0, and so are
that file and `internal/msgsync/phone.go`. The changes are noted at the top of the file. The licence is in
[`internal/msgsync/LICENSE`](internal/msgsync/LICENSE).
