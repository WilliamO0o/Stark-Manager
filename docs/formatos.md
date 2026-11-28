# Cobertura de formatos

Referência pública dArkOS RK3326. Esta tabela registra o catálogo de referência, sem presumir que seja o arquivo instalado no K36. Cada linha preserva uma entrada do XML. A coluna Reconhecidas trata o conteúdo direto identificado por extensão, e a coluna Sem regra de ROM inclui contêineres, auxiliares e conteúdos que exigem análise adicional.

ZIP e 7z são inspecionados separadamente e só geram candidatos quando contêm membros reconhecidos. Formatos de disco e contêineres reconhecidos são comparados pelos seus bytes, sem converter para uma imagem equivalente.

Evidências: [catálogo dArkOS RK3326](https://github.com/christianhaitian/dArkOS/blob/master/Emulationstation/es_systems.cfg.rk3326), [PPSSPP](https://docs.libretro.com/library/ppsspp/), [PCSX ReARMed](https://docs.libretro.com/library/pcsx_rearmed/), [imagens de disco](https://docs.libretro.com/guides/disc-images/) e [Genesis Plus GX](https://docs.libretro.com/library/genesis_plus_gx/).

| Sistema | Pasta | Declaradas | Reconhecidas | Sem regra de ROM |
|---|---|---|---|---|
| Adventure Vision (advision) | /roms/advision/ | .zip .bin .7z |  | .zip .bin .7z |
| Amiga (amiga) | /roms/amiga | .adf .hdf .ipf .lha .m3u .zip | .adf .ipf | .hdf .lha .m3u .zip |
| Amiga CD32 (amigacd32) | /roms/amigacd32/ | .ccd .chd .cue .iso .lha .m3u .mds .nrg | .chd .iso | .ccd .cue .lha .m3u .mds .nrg |
| CPC (amstradcpc) | /roms/amstradcpc | .cpc .dsk .zip .7z |  | .cpc .dsk .zip .7z |
| Apple II (apple2) | /roms/apple2/ | .apple2 .do .dsk .hdv .po .sh .zip |  | .apple2 .do .dsk .hdv .po .sh .zip |
| BBC Micro (bbcmicro) | /roms/bbcmicro/ | .dsd .ssd | .dsd .ssd |  |
| Cave Story (cavestory) | /roms/cavestory/ | .dll .exe .so |  | .dll .exe .so |
| Macintosh (macintosh) | /roms/vmac/ | .cmd .dsk .hvf .img .zip |  | .cmd .dsk .hvf .img .zip |
| GX4000 (gx4000) | /roms/gx4000 | .cpr .dsk .zip | .cpr | .dsk .zip |
| Arcade (arcade) | /roms/arcade/ | .zip .7z .cue |  | .zip .7z .cue |
| Astrocade (astrocade) | /roms/astrocde/ | .zip .bin .7z |  | .zip .bin .7z |
| ChannelF (channelf) | /roms/channelf/ | .bin .rom .chf .zip |  | .bin .rom .chf .zip |
| Capcom System I (cps1) | /roms/cps1/ | .zip .7z .cue |  | .zip .7z .cue |
| Capcom System II (cps2) | /roms/cps2/ | .zip .7z .cue |  | .zip .7z .cue |
| Capcom System III (cps3) | /roms/cps3/ | .zip .7z .cue |  | .zip .7z .cue |
| Mega Duck (megaduck) | /roms/megaduck/ | .bin .zip .7z |  | .bin .zip .7z |
| Daphne (Daphne) | /roms/daphne/ | .daphne |  | .daphne |
| American Laser Games (alg) | /roms/alg/ | .alg |  | .alg |
| MAME2003 (mame2003) | /roms/mame2003/ | .zip .7z |  | .zip .7z |
| MAME2010 (mame2010) | /roms/mame/ | .zip .7z .chd |  | .zip .7z .chd |
| Atomiswave (Sega Atomiswave) | /roms/atomiswave/ | .7z .ist .zip .bin |  | .7z .ist .zip .bin |
| Naomi (naomi) | /roms/naomi/ | .7z .ist .zip .bin .dat |  | .7z .ist .zip .bin .dat |
| 3DO (3do) | /roms/3do/ | .iso .bin .chd .cue | .iso .chd | .bin .cue |
| Pokemon Mini (pokemonmini) | /roms/pokemonmini/ | .7z .min .zip | .min | .7z .zip |
| Atari 800 (atari800) | /roms/atari800/ | .car .xex .atx .bin .atr .rom .zip .7z | .xex .atx .atr | .car .bin .rom .zip .7z |
| Atari 2600 (atari2600) | /roms/atari2600/ | .a26 .bin .zip .7z | .a26 | .bin .zip .7z |
| Atari 5200 (atari5200) | /roms/atari5200/ | .a52 .zip .7z | .a52 | .zip .7z |
| Atari 7800 (atari7800) | /roms/atari7800/ | .a78 .zip .7z | .a78 | .zip .7z |
| Atari ST (atarist) | /roms/atarist/ | .st .msa .stx .dim .ipf .zip | .st .msa .stx .ipf | .dim .zip |
| Atari XEGS (atarixegs) | /roms/atarixegs/ | .car .xex .atx .bin .atr .rom .zip .7z | .xex .atx .atr | .car .bin .rom .zip .7z |
| Atari Jaguar (jaguar) | /roms/atarijaguar/ | .j64 .jag .rom .abs .cof .bin .prg | .j64 .jag | .rom .abs .cof .bin .prg |
| Atari Lynx (atarilynx) | /roms/atarilynx/ | .lnx .zip .7z | .lnx | .zip .7z |
| WonderSwan (wonderswan) | /roms/wonderswan/ | .ws .wsc .pc2 .zip .7z | .ws .wsc | .pc2 .zip .7z |
| WonderSwan Color (wonderswancolor) | /roms/wonderswancolor/ | .ws .wsc .pc2 .zip .7z | .ws .wsc | .pc2 .zip .7z |
| Odyssey2 (odyssey2) | /roms/odyssey2/ | .bin |  | .bin |
| PC Engine (pcengine) | /roms/pcengine/ | .pce .bin .zip .7z | .pce | .bin .zip .7z |
| PC Engine CD (pcenginecd) | /roms/pcenginecd/ | .pce .ccd .iso .img .chd .cue .m3u | .iso .chd | .pce .ccd .img .cue .m3u |
| Turbografx 16 (turbografx16) | /roms/turbografx | .pce .chd .zip .7z | .pce | .chd .zip .7z |
| Turbografx CD (turbografxcd) | /roms/turbografxcd | .pce .ccd .iso .img .chd .zip .cue .m3u | .iso .chd | .pce .ccd .img .zip .cue .m3u |
| Super Grafx (supergrafx) | /roms/supergrafx/ | .pce .sgx .cue .ccd .chd .zip .7z | .pce .sgx | .cue .ccd .chd .zip .7z |
| Famicom (famicom) | /roms/famicom/ | .nes .unif .unf .zip .7z | .nes .unif .unf | .zip .7z |
| Famicom Disk System (famicom disk system) | /roms/fds/ | .nes .unif .unf .fds .zip .7z | .nes .unif .unf .fds | .zip .7z |
| Super Famicom (sfc) | /roms/sfc/ | .sfc .smc .zip .7z | .sfc .smc | .zip .7z |
| NES (nes) | /roms/nes/ | .nes .zip .7z | .nes | .zip .7z |
| SuFami Turbo (snes) | /roms/sufami/ | .smc .zip .7z |  | .smc .zip .7z |
| Satellaview (satellaview) | /roms/satellaview/ | .smc .sfc .bs .zip .7z | .smc .sfc | .bs .zip .7z |
| Super NES (snes) | /roms/snes/ | .smc .sfc .fig .zip .7z | .smc .sfc .fig | .zip .7z |
| Super NES CD (snesmsu) | /roms/snesmsu1/ | .smc .sfc .zip .7z | .smc .sfc | .zip .7z |
| Super NES Hacks (snes-hacks) | /roms/snes-hacks/ | .smc .fig .bs .st .sfc .gd3 .gd7 .dx2 .bsx .swc .zip .7z | .smc .fig .sfc .swc | .bs .st .gd3 .gd7 .dx2 .bsx .zip .7z |
| N64 (n64) | /roms/n64/ | .7z .n64 .v64 .z64 .zip | .n64 .v64 .z64 | .7z .zip |
| N64DD (n64dd) | /roms/n64dd/ | .d64 .n64dd .ndd .n64 .z64 |  | .d64 .n64dd .ndd .n64 .z64 |
| Love2d (love2d) | /roms/love2d | .love |  | .love |
| Virtualboy (virtualboy) | /roms/virtualboy/ | .vb .vboy .zip .7z | .vb .vboy | .zip .7z |
| Game Boy (gb) | /roms/gb/ | .gb .gbc .dmg .zip .7z | .gb | .gbc .dmg .zip .7z |
| Game Boy Color (gbc) | /roms/gbc/ | .gb .gbc .dmg .zip .7z | .gbc | .gb .dmg .zip .7z |
| Game Boy Advance (gba) | /roms/gba/ | .gb .gbc .gba .zip .7z | .gba | .gb .gbc .zip .7z |
| Game and Watch (gameandwatch) | /roms/gameandwatch | .mgw |  | .mgw |
| Super Game Boy (sgb) | /roms/sgb/ | .gb .gbc .dmg .zip .7z |  | .gb .gbc .dmg .zip .7z |
| NDS (nds) | /roms/nds/ | .7z .nds .zip | .nds | .7z .zip |
| SG-1000 (sg-1000) | /roms/sg-1000/ | .mdx .md .smd .gen .bin .cue .iso .sms .gg .sg .sgd .68k .chd .zip .7z | .sg | .mdx .md .smd .gen .bin .cue .iso .sms .gg .sgd .68k .chd .zip .7z |
| Master System (mastersystem) | /roms/mastersystem/ | .mdx .md .smd .gen .bin .cue .iso .sms .gg .sg .sgd .68k .chd .zip .7z | .sms | .mdx .md .smd .gen .bin .cue .iso .gg .sg .sgd .68k .chd .zip .7z |
| Megadrive (megadrive) | /roms/megadrive/ | .mdx .md .smd .gen .bin .cue .iso .sms .gg .sg .sgd .68k .chd .zip .7z | .mdx .md .smd .gen | .bin .cue .iso .sms .gg .sg .sgd .68k .chd .zip .7z |
| Megadrive MSU (megadrivemsu) | /roms/msumd/ | .md |  | .md |
| Genesis (genesis) | /roms/genesis/ | .mdx .md .smd .gen .bin .cue .iso .sms .gg .sg .sgd .68k .chd .zip .7z | .mdx .md .smd .gen | .bin .cue .iso .sms .gg .sg .sgd .68k .chd .zip .7z |
| Sega CD (segacd) | /roms/segacd/ | .mdx .md .smd .gen .cue .iso .sms .gg .sg .68k .chd .zip .7z .m3u | .iso .chd | .mdx .md .smd .gen .cue .sms .gg .sg .68k .zip .7z .m3u |
| Sega 32X (sega32x) | /roms/sega32x/ | .32x .smd .bin .chd .md .gen .cue .iso .sms .68k .zip .7z | .32x | .smd .bin .chd .md .gen .cue .iso .sms .68k .zip .7z |
| Saturn (saturn) | /roms/saturn/ | .img .cue .chd .iso .m3u | .chd .iso | .img .cue .m3u |
| Dreamcast (dreamcast) | /roms/dreamcast/ | .7z .gdi .cdi .cue .chd .m3u | .cdi .chd | .7z .gdi .cue .m3u |
| Dreamcast VMU (vmu) | /roms/vmu/ | .vms .bin |  | .vms .bin |
| Game Gear (gamegear) | /roms/gamegear/ | .bin .gg .zip .7z | .gg | .bin .zip .7z |
| Pico (pico) | /roms/pico | .mdx .md .smd .gen .bin .cue .iso .sms .gg .sg .sgd .68k .chd .zip .7z |  | .mdx .md .smd .gen .bin .cue .iso .sms .gg .sg .sgd .68k .chd .zip .7z |
| Neo Geo (neogeo) | /roms/neogeo/ | .7z .cue .neo .zip | .neo | .7z .cue .zip |
| Neo Geo CD (neogeocd) | /roms/neogeocd/ | .cue .chd .m3u | .chd | .cue .m3u |
| Neo Geo Pocket (ngp) | /roms/ngp/ | .ngp .ngc .zip .7z | .ngp .ngc | .zip .7z |
| Neo Geo Pocket Color (ngpc) | /roms/ngpc/ | .ngp .ngc .zip .7z | .ngp .ngc | .zip .7z |
| OpenBOR (openbor) | /roms/openbor/ | .pak |  | .pak |
| PlayStation (psx) | /roms/psx/ | .cue .img .mdf .pbp .toc .cbn .m3u .ccd .chd .zip .7z .iso | .chd | .cue .img .mdf .pbp .toc .cbn .m3u .ccd .zip .7z .iso |
| PlayStation Portable (ppsspp) | /roms/psp/ | .chd .cso .iso .pbp | .chd .cso .iso | .pbp |
| Playstation Portable Minis (pspminis) | /roms/pspminis/ | .chd .cso .iso .pbp | .chd .cso .iso | .pbp |
| Intellivision (intellivision) | /roms/intellivision/ | .bin .int .zip .7z |  | .bin .int .zip .7z |
| ColecoVision (coleco) | /roms/coleco/ | .rom .ri .mx1 .mx2 .col .dsk .cas .sg .sc .m3u .zip .7z | .col | .rom .ri .mx1 .mx2 .dsk .cas .sg .sc .m3u .zip .7z |
| Tic-80 (tic-80) | /roms/tic80/ | .tic |  | .tic |
| Vectrex (vectrex) | /roms/vectrex/ | .vec .zip .7z | .vec | .zip .7z |
| MSX (msx) | /roms/msx/ | .cas .dsk .mx1 .mx2 .rom .zip .m3u .7z |  | .cas .dsk .mx1 .mx2 .rom .zip .m3u .7z |
| MSX 2 (msx2) | /roms/msx2/ | .cas .dsk .mx1 .mx2 .rom .zip .m3u .7z |  | .cas .dsk .mx1 .mx2 .rom .zip .m3u .7z |
| ZX81 (zx81) | /roms/zx81/ | .p .tzx .zip |  | .p .tzx .zip |
| ZX Spectrum (zxspectrum) | /roms/zxspectrum/ | .sna .szx .z80 .tap .tzx .gz .udi .mgt .img .trd .scl .dsk .zip .7z | .sna .szx .z80 | .tap .tzx .gz .udi .mgt .img .trd .scl .dsk .zip .7z |
| Sharp X1 (x1) | /roms/x1/ | .dx1 .zip .2d .2hd .tfd .d88 .88d .hdm .xdf .dup .cmd |  | .dx1 .zip .2d .2hd .tfd .d88 .88d .hdm .xdf .dup .cmd |
| Sharp x68000 (x68000) | /roms/x68000/ | .dim .zip .2hd .d88 .88d .hdm .hdf .xdf .dup .cmd .m3u .img | .dim .2hd .hdm .hdf .xdf | .zip .d88 .88d .dup .cmd .m3u .img |
| C16 (c16) | /roms/c16/ | .7z .bin .cmd .crt .d2m .d4m .d64 .d6z .d71 .d7z .d80 .d81 .d82 .d8z .g41 .g4z .g64 .g6z .gz .m3u .nbz .nib .p00 .prg .t64 .tap .tcrt .vfl .vsf .x64 .x6z .zip |  | .7z .bin .cmd .crt .d2m .d4m .d64 .d6z .d71 .d7z .d80 .d81 .d82 .d8z .g41 .g4z .g64 .g6z .gz .m3u .nbz .nib .p00 .prg .t64 .tap .tcrt .vfl .vsf .x64 .x6z .zip |
| C64 (c64) | /roms/c64/ | .7z .bin .cmd .crt .d2m .d4m .d64 .d6z .d71 .d7z .d80 .d81 .d82 .d8z .g41 .g4z .g64 .g6z .gz .m3u .nbz .nib .p00 .prg .t64 .tap .tcrt .vfl .vsf .x64 .x6z .zip | .crt .d64 .g64 .t64 | .7z .bin .cmd .d2m .d4m .d6z .d71 .d7z .d80 .d81 .d82 .d8z .g41 .g4z .g6z .gz .m3u .nbz .nib .p00 .prg .tap .tcrt .vfl .vsf .x64 .x6z .zip |
| C128 (c128) | /roms/c128/ | .7z .bin .cmd .crt .d2m .d4m .d64 .d6z .d71 .d7z .d80 .d81 .d82 .d8z .g41 .g4z .g64 .g6z .gz .m3u .nbz .nib .p00 .prg .t64 .tap .tcrt .vfl .vsf .x64 .x6z .zip | .crt .d64 .g64 .t64 | .7z .bin .cmd .d2m .d4m .d6z .d71 .d7z .d80 .d81 .d82 .d8z .g41 .g4z .g6z .gz .m3u .nbz .nib .p00 .prg .tap .tcrt .vfl .vsf .x64 .x6z .zip |
| VIC-20 (vic20) | /roms/vic20 | .20 .40 .60 .7z .a0 .b0 .bin .cmd .crt .d2m .d4m .d64 .d6z .d71 .d7z .d80 .d81 .d82 .d8z .g41 .g4z .g64 .g6z .gz .m3u .nbz .nib .p00 .prg .rom .t64 .tap .tcrt .vfl .vsf .x64 .x6z .zip |  | .20 .40 .60 .7z .a0 .b0 .bin .cmd .crt .d2m .d4m .d64 .d6z .d71 .d7z .d80 .d81 .d82 .d8z .g41 .g4z .g64 .g6z .gz .m3u .nbz .nib .p00 .prg .rom .t64 .tap .tcrt .vfl .vsf .x64 .x6z .zip |
| Videopac G7000 (videopac) | /roms/videopac | .bin .zip |  | .bin .zip |
| PC98 (pc98) | /roms/pc98/ | .cmd .d88 .fdi .hdi .zip | .hdi | .cmd .d88 .fdi .zip |
| PC-FX (pcfx) | /roms/pcfx/ | .chd .zip .cue .ccd .toc | .chd | .zip .cue .ccd .toc |
| DOS (msdos) | /roms/dos/ | .exe .com .bat .conf .cue .iso .zip .m3u .dosz |  | .exe .com .bat .conf .cue .iso .zip .m3u .dosz |
| TI99 (ti99) | /roms/ti99/ | .ctg |  | .ctg |
| Supervision (supervision) | /roms/supervision/ | .bin .zip .7z |  | .bin .zip .7z |
| Doom (doom) | /roms/doom/ | .wad .sh .doom |  | .wad .sh .doom |
| Wolfenstein (wolf) | /roms/wolf/ | .wolf .ecwolf |  | .wolf .ecwolf |
| Arduboy (arduboy) | /roms/arduboy/ | .hex |  | .hex |
| EasyRPG (easyrpg) | /roms/easyrpg/ | .easyrpg .zip |  | .easyrpg .zip |
| Super Cassette Vision (scv) | /roms/scv/ | .0 .bin .cart .rom .zip |  | .0 .bin .cart .rom .zip |
| Microvision (microvision) | /roms/mv | .bin |  | .bin |
| ONScripter (onscripter) | /roms/onscripter/ | .dat .txt |  | .dat .txt |
| PICO-8 (pico-8) | /roms/pico-8/carts/ | .png .p8 |  | .png .p8 |
| Palm (palm) | /roms/palm/ | .img .prc |  | .img .prc |
| P/ECE (piece) | /roms/piece/ | .pex .pfi |  | .pex .pfi |
| PuzzleScript (puzzlescript) | /roms/puzzlescript/ | .pz .pzp |  | .pz .pzp |
| J2ME (j2me) | /roms/j2me/ | .jar |  | .jar |
| Enterprise 64/128 (enterprise) | /roms/enterprise/ | .128 .bas .com .dsk .dtf .img .tap .trn |  | .128 .bas .com .dsk .dtf .img .tap .trn |
| TV-Computer (videoton) | /roms/tvc/ | .cas |  | .cas |
| Vircon32 (vircon32) | /roms/vircon32/ | .v32 |  | .v32 |
| Theodore Thomson (thomson) | /roms/thomson/ | .fd .k7 .m5 .m7 .rom .sap |  | .fd .k7 .m5 .m7 .rom .sap |
| Dragon 32/64 (dragon32) | /roms/dragon32/ | .bin .cas .ccc .dsk .rom .wav .zip |  | .bin .cas .ccc .dsk .rom .wav .zip |
| Color Computer 3 (coco) | /roms/coco3/ | .bin .cas .ccc .dsk .rom .wav .zip |  | .bin .cas .ccc .dsk .rom .wav .zip |
| GameTank (gametank) | /roms/gametank/ | .7z .gtr .zip |  | .7z .gtr .zip |
| WASM-4 (wasm-4) | /roms/wasm4/ | .wasm |  | .wasm |
| LowRes NX (lowresnx) | /roms/lowresnx/ | .nx |  | .nx |
| Solarus (solarus) | /roms/solarus/ | .solarus .zip |  | .solarus .zip |
| Ports (ports) | /roms/ports/ | .sh |  | .sh |
| SCUMM Virtual Machine (scummvm) | /roms/scummvm/ | .scummvm |  | .scummvm |
| Uzebox (uzebox) | /roms/uzebox/ | .uze |  | .uze |
| Zeebo (zeebo) | /roms/zeebo | .7z .mod .zip |  | .7z .mod .zip |
| Movies (videos) | /roms/movies/ | .mp4 .avi .mpeg .mkv .mov |  | .mp4 .avi .mpeg .mkv .mov |
| Gamate (gamate) | /roms/gamate/ | .bin .gam |  | .bin .gam |
| Retroarch (retroarch) | /opt/cmds/ | .sh |  | .sh |
