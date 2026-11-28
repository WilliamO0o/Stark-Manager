# Levantamento das extensões nos backups

Levantamento de 28/11/2026 com nomes e metadados de arquivos regulares. Inclui todas as pastas de primeiro nível, inclusive vazias e auxiliares, e uma linha para arquivos soltos na raiz. A coluna de extensões indica contagens **EASYROMS/EEROMS**. A leitura encontrou 34.904 arquivos em EASYROMS e 50.580 em EEROMS, sem erros de listagem.

As colunas de regra mostram o que pode ser inferido pelos nomes. “ROM” indica uma extensão coberta pelo Stark, inclusive quando o formato provável aponta para outro sistema. “Índice” indica contêiner reconhecido cuja classificação depende dos membros. Nenhum índice foi aberto neste levantamento. “Aux.” indica regras conhecidas de mídia, saves ou metadados, ou uma pasta de suporte. Arquivos exclusivamente em subpastas auxiliares comuns ficam como “fora do contexto de ROM”. Arquivos de uma mesma extensão ainda podem ter papéis diferentes. “Sem regra” inclui extensões genéricas, auxiliares sem categoria própria e arquivos sem extensão.

A última coluna cruza os nomes observados com as extensões declaradas na referência pública do dArkOS RK3326. A referência agrega declarações quando mais de um registro do catálogo aponta para a mesma pasta. O catálogo instalado no K36 não estava disponível. As declarações públicas não confirmam os bytes dos arquivos nem tornam lançadores ou imagens de mídia em jogos.

[Catálogo público do dArkOS RK3326](https://github.com/christianhaitian/dArkOS/blob/master/Emulationstation/es_systems.cfg.rk3326) · [PX68k](https://docs.libretro.com/library/px68k/#extensions) · [PPSSPP](https://docs.libretro.com/library/ppsspp/#extensions) · [PCSX ReARMed e PBP](https://docs.libretro.com/library/pcsx_rearmed/#pbp)

| Pasta | Extensões encontradas (EASY/EER) | Reconhecidas ou tratadas | Sem regra | Exemplos sem regra | Encontradas e declaradas na referência |
|---|---|---|---|---|---|---|
| (raiz) | — | — | — | — | sem entrada na referência |
| 3do | — | — | — | — | — |
| alg | .alg 1/0 | — | .alg | Scan_for_new_games.alg | .alg |
| amiga | .a1200 0/1, .a500 0/2, .a600 0/1, .default 0/1, .jpg 0/7, .library 0/24, .png 0/1893, .prefs 0/1, .rtb 0/5, .uae 0/1, .xml 0/1, .zip 0/1831, ∅ 0/33 | Índice .zip; Aux. .jpg, .png, .xml | .a1200, .a500, .a600, .default, .library, .prefs, .rtb, .uae, ∅ | WHDLoad/Devs/Kickstarts/kick40068.A1200, WHDLoad/Devs/Kickstarts/kick33180.A500 | .zip |
| amigacd32 | — | — | — | — | — |
| amstradcpc | — | — | — | — | — |
| arcade | .cfg 0/20, .fs 0/148, .hi 0/118, .ini 0/1, .jpg 0/2, .nv 0/90, .png 0/647, .xml 0/1 | Aux. .jpg, .png, .xml | .cfg, .fs, .hi, .ini, .nv | mame2003-plus/cfg/9ballsht.cfg, fba/2020bb.fs | — |
| astrocde | .cfg 2/0 | — | .cfg | mame/cfg/astrocde.cfg | — |
| atari2600 | .png 0/650, .xml 0/2, .zip 0/650 | Índice .zip; Aux. .png, .xml | — | — | .zip |
| atari5200 | .jpg 0/1, .png 0/68, .xml 0/1, .zip 0/68 | Índice .zip; Aux. .jpg, .png, .xml | — | — | .zip |
| atari7800 | .png 0/61, .xml 0/2, .zip 0/61 | Índice .zip; Aux. .png, .xml | — | — | .zip |
| atari800 | .xml 1/0 | Aux. .xml | — | — | — |
| atarijaguar | — | — | — | — | — |
| atarilynx | .png 0/76, .xml 1/1, .zip 0/76 | Índice .zip; Aux. .png, .xml | — | — | .zip |
| atarist | — | — | — | — | — |
| atarixegs | — | — | — | — | — |
| atomiswave | .nvmem 0/12, .nvmem2 0/12, .old 0/1, .png 0/10, .xml 0/2, .zip 0/5 | Índice .zip; Aux. .png, .xml | .nvmem, .nvmem2, .old | demofist.zip.nvmem, demofist.zip.nvmem2 | .zip |
| backup | — | — | — | — | sem entrada na referência |
| bezels | .cfg 0/10, .png 0/12 | Aux. .cfg, .png | — | — | sem entrada na referência |
| BGM | .ogg 0/6 | Aux. .ogg | — | — | sem entrada na referência |
| bgmusic | — | — | — | — | sem entrada na referência |
| bios | .1024 0/1, .7z 0/1, .a1200 0/2, .a4000 0/1, .a500 0/3, .a600 0/1, .access 0/1, .bak 0/1, .bin 8/202, .bios 0/5, .bmp 0/3, .boilerplate 0/1, .brm 0/3, .cd32 0/1, .cdi 0/1, .certs 0/1, .cfg 0/3, .col 0/1, .conf 0/1, .dat 2/49, .diff 0/1, .dll 0/2, .exe 0/2, .ext 0/1, .fnt 0/3, .fsh 0/18, .gg 0/1, .hi 0/2, .ic1 0/2, .ico 0/2, .img 0/3, .inf 0/1, .ini 1/4387, .ja 0/1, .jar 0/1, .jfc 0/2, .keys 0/7, .lo 0/2, .log 0/2, .mec 0/3, .meta 0/2, .mid 0/233, .min 0/1, .nrg 0/1, .nvm 0/3, .nvmem 0/1, .nvmem2 0/1, .pal 0/1, .pce 0/5, .pch 0/7, .pg2 0/2, .pgf 0/18, .png 0/485, .policy 0/7, .prefs 0/2, .prefs_backup 0/1, .properties 0/5, .rmp 0/1, .rom 0/358, .rom0 0/1, .rom1 0/1, .rtb 0/5, .sav 0/2, .security 0/1, .sfc 0/1, .sfix 0/1, .sha 0/1, .shaders 0/7, .sm1 0/1, .smc 0/1, .sms 0/3, .so 0/38, .sp1 0/6, .srm 0/2, .sym 0/1, .template 0/2, .ttf 0/1, .txt 0/17, .vsh 0/7, .wad 0/2, .wav 0/433, .x1 0/1, .x1t 0/1, .xml 1/35, .zim 0/4, .zip 0/120, ∅ 0/56 | Aux. .1024, .7z, .a1200, .a4000, .a500, .a600, .access, .bak, .bin, .bios, .bmp, .boilerplate, .brm, .cd32, .cdi, .certs, .cfg, .col, .conf, .dat, .diff, .dll, .exe, .ext, .fnt, .fsh, .gg, .hi, .ic1, .ico, .img, .inf, .ini, .ja, .jar, .jfc, .keys, .lo, .log, .mec, .meta, .mid, .min, .nrg, .nvm, .nvmem, .nvmem2, .pal, .pce, .pch, .pg2, .pgf, .png, .policy, .prefs, .prefs_backup, .properties, .rmp, .rom, .rom0, .rom1, .rtb, .sav, .security, .sfc, .sfix, .sha, .shaders, .sm1, .smc, .sms, .so, .sp1, .srm, .sym, .template, .ttf, .txt, .vsh, .wad, .wav, .x1, .x1t, .xml, .zim, .zip, ∅ | — | — | sem entrada na referência |
| c128 | — | — | — | — | — |
| c16 | — | — | — | — | — |
| c64 | — | — | — | — | — |
| channelf | — | — | — | — | — |
| coleco | — | — | — | — | — |
| cps1 | .cfg 4/0, .hi 3/23, .mp4 32/0, .nv 4/8, .old 1/0, .png 33/30, .xml 1/1, .zip 32/31 | Índice .zip; Aux. .mp4, .png, .xml | .cfg, .hi, .nv, .old | mame2003-plus/cfg/1941j.cfg, mame2003-plus/hi/1941j.hi | .zip |
| cps2 | .hi 0/29, .mp4 38/0, .nv 20/41, .old 1/0, .png 38/37, .xml 1/1, .zip 37/37 | Índice .zip; Aux. .mp4, .png, .xml | .hi, .nv, .old | fba/1944.hi, 1944.nv | .zip |
| cps3 | .fs 7/8, .hi 1/1, .mp4 6/0, .old 1/0, .png 6/7, .xml 1/1, .zip 4/6 | Índice .zip; Aux. .mp4, .png, .xml | .fs, .hi, .old | sfiii2.fs, fbneo/sfiii2.hi | .zip |
| daphne | — | — | — | — | — |
| doom | — | — | — | — | — |
| dos | — | — | — | — | — |
| dreamcast | .bin 3/5, .cdi 5/0, .chd 0/3, .jpg 0/4, .old 1/0, .png 26/16, .xml 1/1 | ROM .cdi, .chd; Aux. .jpg, .png, .xml | .bin, .old | Crazy Taxi 2.A1.bin, gamelist.xml.old | .cdi, .chd |
| easyrpg | .easyrpg 1/0, .ldb 1/0, .txt 1/0, .xml 1/0 | Aux. .xml | .easyrpg, .ldb, .txt | Scan_for_new_games.easyrpg, menu.ldb | .easyrpg |
| famicom | .db 1/0, .jpg 0/67, .mp4 100/0, .old 1/0, .png 3092/2635, .srm 0/1, .xml 1/1, .zip 1639/1833 | Índice .zip; Aux. .jpg, .mp4, .png, .srm, .xml; Fora do contexto de ROM .db | .old | gamelist.xml.old | .zip |
| fbneo | .cfg 0/11, .dat 0/9, .fs 0/71, .hi 0/121, .ini 0/1, .jpg 0/3, .nv 0/71, .png 0/6494, .txt 0/1, .xml 0/2, .zip 0/2220 | Índice .zip; Aux. .jpg, .png, .xml | .cfg, .dat, .fs, .hi, .ini, .nv, .txt | mame2003/cfg/castfant.cfg, clrmamepro/FB Alpha v0.2.97.43 (ClrMame Pro XML).dat | sem entrada na referência |
| fds | .fds 0/201, .nes 0/2, .png 0/199, .rom 0/1, .xml 0/2 | ROM .fds, .nes; Aux. .png, .xml | .rom | disksys.rom | .fds, .nes |
| gameandwatch | — | — | — | — | — |
| gamegear | .old 1/0, .png 264/335, .srm 8/1, .xml 1/1, .zip 263/335 | Índice .zip; Aux. .png, .srm, .xml | .old | gamelist.xml.old | .zip |
| gb | .gb 425/0, .jpg 0/3, .old 1/0, .png 491/834, .srm 4/0, .xml 2/1, .zip 3250/835 | ROM .gb; Índice .zip; Aux. .jpg, .png, .srm, .xml | .old | gamelist.xml.old | .gb, .zip |
| gba | .7z 0/1060, .ini 1/0, .jpg 0/6, .old 1/0, .png 1747/1054, .srm 38/7, .state 2/0, .xml 1/1, .zip 1081/0 | Índice .7z, .zip; Aux. .jpg, .png, .srm, .state, .xml | .ini, .old | desktop.ini, gamelist.xml.old | .7z, .zip |
| gbc | .gbc 56/0, .jpg 0/10, .old 1/0, .png 546/586, .rtc 2/0, .srm 11/0, .xml 2/1, .zip 2043/597 | ROM .gbc; Índice .zip; Aux. .jpg, .png, .rtc, .srm, .xml | .old | gamelist.xml.old | .gbc, .zip |
| genesis | .7z 0/15, .jpg 0/9, .png 0/926, .xml 0/1, .zip 0/877 | Índice .7z, .zip; Aux. .jpg, .png, .xml | — | — | .7z, .zip |
| igs | .cfg 0/11, .fs 0/52, .hi 0/1, .ini 0/1, .nv 0/2, .png 0/30, .xml 0/1, .zip 0/30, ∅ 0/4 | Índice .zip; Aux. .png, .xml | .cfg, .fs, .hi, .ini, .nv, ∅ | mame/cfg/___empty.cfg, ddp2.fs | sem entrada na referência |
| intellivision | — | — | — | — | — |
| launchimages | .ascii 1/1, .jpg 1/1 | Aux. .ascii, .jpg | — | — | sem entrada na referência |
| lowresnx | — | — | — | — | — |
| mame | .cfg 1/9, .hi 0/5, .ini 0/1, .nv 0/6, .png 0/67, .xml 0/2, .zip 0/52 | Índice .zip; Aux. .png, .xml | .cfg, .hi, .ini, .nv | mame2003-plus/cfg/default.cfg, fbneo/arabfgt.hi | .zip |
| mame2003 | .cfg 613/0, .dat 11/0, .fs 32/0, .hi 271/0, .ini 2/0, .mp4 43/0, .nv 290/0, .old 1/0, .png 1921/0, .txt 2/0, .xml 1/0, .zip 1934/0, ∅ 7/0 | Índice .zip; Aux. .mp4, .png, .xml | .cfg, .dat, .fs, .hi, .ini, .nv, .old, .txt, ∅ | # TMNT #/mame2003-plus/cfg/default.cfg, clrmamepro/advancemame/advmame.dat | .zip |
| mastersystem | .png 0/329, .xml 0/1, .zip 0/329 | Índice .zip; Aux. .png, .xml | — | — | .zip |
| megadrive | .7z 0/496, .bin 306/0, .jpg 0/8, .old 1/0, .png 869/903, .smd 2/0, .srm 3/0, .xml 1/2, .zip 913/313 | ROM .smd; Índice .7z, .zip; Aux. .jpg, .png, .srm, .xml | .bin, .old | Featured Games/001 Sonic 1.bin, gamelist.xml.old | .7z, .bin, .smd, .zip |
| megaduck | — | — | — | — | — |
| mplayer | — | — | — | — | sem entrada na referência |
| msumd | — | — | — | — | — |
| msx | .png 0/218, .xml 0/2, .zip 0/184 | Índice .zip; Aux. .png, .xml | — | — | .zip |
| msx2 | .png 0/118, .xml 0/1, .zip 0/119 | Índice .zip; Aux. .png, .xml | — | — | .zip |
| n64 | .jpg 0/1, .n64 187/1, .old 1/0, .png 324/119, .srm 37/45, .state 2/0, .state1 2/0, .v64 0/5, .xml 1/2, .z64 0/19 | ROM .n64, .v64, .z64; Aux. .jpg, .png, .srm, .state, .state1, .xml | .old | gamelist.xml.old | .n64, .v64, .z64 |
| n64dd | — | — | — | — | — |
| naomi | .eeprom 0/8, .nvmem 0/8, .png 0/101, .xml 0/1, .zip 0/6 | Índice .zip; Aux. .png, .xml | .eeprom, .nvmem | asndynmt.zip.eeprom, asndynmt.zip.nvmem | .zip |
| nds | .dss 1/0, .dsv 10/0, .old 1/0, .png 16/139, .xml 1/2, .zip 15/86 | Índice .zip; Aux. .png, .xml; Fora do contexto de ROM .dss | .dsv, .old | backup/Assassin's Creed - Altair's Chronicles.dsv, gamelist.xml.old | .zip |
| neogeo | .fs 17/4, .hi 1/0, .mp4 140/0, .old 1/0, .png 624/145, .xml 1/1, .zip 205/118 | Índice .zip; Aux. .mp4, .png, .xml | .fs, .hi, .old | pnyaa.fs, # METAL SLUG #/fbneo/mslug2.hi | .zip |
| neogeocd | — | — | — | — | — |
| nes | .jpg 0/33, .nes 500/0, .old 1/0, .png 0/2560, .srm 0/1, .xml 1/2, .zip 0/887 | ROM .nes; Índice .zip; Aux. .jpg, .png, .srm, .xml | .old | gamelist.xml.old | .nes, .zip |
| ngp | .flash 0/1, .jpg 0/1, .png 0/9, .xml 0/1, .zip 0/10 | Índice .zip; Aux. .jpg, .png, .xml | .flash | Baseball Stars (Japan, Europe).flash | .zip |
| ngpc | .jpg 0/2, .png 0/37, .xml 0/3, .zip 0/40 | Índice .zip; Aux. .jpg, .png, .xml | — | — | .zip |
| odyssey2 | — | — | — | — | — |
| openbor | — | — | — | — | — |
| pc98 | — | — | — | — | — |
| pcengine | .jpg 19/0, .old 1/0, .pce 69/0, .png 290/358, .srm 11/12, .xml 2/1, .zip 290/287 | ROM .pce; Índice .zip; Aux. .jpg, .png, .srm, .xml | .old | gamelist.xml.old | .pce, .zip |
| pcenginecd | — | — | — | — | — |
| pcfx | — | — | — | — | — |
| pico-8 | .txt 6/6 | — | .txt | sdl_controllers.txt | — |
| pokemini | .eep 0/2, .png 0/35, .xml 0/1, .zip 0/17 | Índice .zip; Aux. .png, .xml | .eep | Pokemon Puzzle Collection (Germany).zip#Pokemon Puzzle Collection (Germany).eep | sem entrada na referência |
| pokemonmini | — | — | — | — | — |
| ports | — | — | — | — | — |
| psp | .at3 0/1, .bin 5/7, .cso 18/23, .dat 0/2, .glshadercache 10/15, .go 1/1, .ini 55/65, .iso 8/0, .jpg 0/1, .old 1/0, .png 38/39, .sdl 1/1, .sfo 5/9, .xml 1/2 | ROM .cso, .iso; Aux. .jpg, .png, .xml; Fora do contexto de ROM .at3, .bin, .dat, .glshadercache, .go, .ini, .sdl, .sfo | .old | gamelist.xml.old | .cso, .iso |
| pspminis | .cso 0/220, .jpg 0/1, .png 0/228, .xml 0/2 | ROM .cso; Aux. .jpg, .png, .xml | — | — | .cso |
| psx | .chd 0/19, .dat 0/1, .old 1/0, .pbp 23/0, .png 80/31, .srm 11/4, .xml 1/1 | ROM .chd; Aux. .png, .srm, .xml | .dat, .old, .pbp | Bloody Roar II.PBP, Playstation.dat | .chd, .pbp |
| satellaview | — | — | — | — | — |
| saturn | .bin 0/1, .cfg 0/1, .chd 0/7, .config 0/9, .jpg 0/1, .json 0/1, .png 0/20, .xml 0/1 | ROM .chd; Aux. .jpg, .png, .xml | .bin, .cfg, .config, .json | yabasanshiro/backup.bin, yabasanshiro/input.cfg | .chd |
| savestates | .ini 0/36 | Aux. .ini | — | — | sem entrada na referência |
| screenshots | .png 0/1 | Aux. .png | — | — | sem entrada na referência |
| scummvm | .old 1/0, .scummvm 2/0, .xml 1/0 | Aux. .xml | .old, .scummvm | Scan_for_new_games.scummvm, gamelist.xml.old | .scummvm |
| sega32x | .png 0/46, .srm 0/1, .xml 0/1, .zip 0/36 | Índice .zip; Aux. .png, .srm, .xml | — | — | .zip |
| segacd | .brm 0/2, .chd 0/8, .png 0/8, .xml 0/2 | ROM .chd; Aux. .png, .xml | .brm | 4Mbit_cart.brm | .chd |
| sfc | .7z 0/466, .cfg 2/0, .jpg 0/5, .old 1/0, .png 628/500, .sfc 170/0, .smc 281/0, .srm 2/0, .xml 1/3, .zip 0/41 | ROM .sfc, .smc; Índice .7z, .zip; Aux. .jpg, .old, .png, .srm, .xml | .cfg | Featured Games/sfc.cfg | .7z, .sfc, .smc, .zip |
| sg-1000 | .7z 0/73, .png 0/73, .xml 0/1 | Índice .7z; Aux. .png, .xml | — | — | .7z |
| sgb | — | — | — | — | — |
| snes | .7z 0/40, .jpg 0/45, .mp4 130/0, .old 1/0, .png 1654/2115, .srm 27/3, .state 3/0, .xml 1/1, .zip 1332/801 | Índice .7z, .zip; Aux. .jpg, .mp4, .old, .png, .srm, .state, .xml | — | — | .7z, .zip |
| snes-hacks | — | — | — | — | — |
| snesh | .jpg 0/3, .old 0/1, .png 0/153, .srm 0/4, .xml 0/1, .zip 0/156 | Índice .zip; Aux. .jpg, .png, .srm, .xml | .old | gamelist.xml.old | sem entrada na referência |
| snesmsu1 | — | — | — | — | — |
| solarus | — | — | — | — | — |
| sufami | — | — | — | — | — |
| supergrafx | .png 0/318, .srm 0/4, .xml 0/2, .zip 0/291 | Índice .zip; Aux. .png, .srm, .xml | — | — | .zip |
| supervision | .png 0/45, .xml 0/2, .zip 0/45 | Índice .zip; Aux. .png, .xml | — | — | .zip |
| System Volume Information | .dat 1/0, ∅ 1/0 | Aux. .dat, ∅ | — | — | sem entrada na referência |
| themes | .idx 9/0, .jpg 743/0, .m3u 1/0, .m4v 138/0, .md 9/0, .mp3 26/0, .mp4 2/0, .ogg 94/0, .otf 7/0, .pack 9/0, .pdn 1/0, .png 1999/0, .psd 9/0, .sample 99/0, .svg 461/0, .ttf 20/0, .txt 1/0, .wav 6/0, .xml 1242/0, .yml 3/0, ∅ 116/0 | Aux. .idx, .jpg, .m3u, .m4v, .md, .mp3, .mp4, .ogg, .otf, .pack, .pdn, .png, .psd, .sample, .svg, .ttf, .txt, .wav, .xml, .yml, ∅ | — | — | sem entrada na referência |
| ti99 | — | — | — | — | — |
| tic80 | — | — | — | — | — |
| tools | .sh 1/1, ∅ 2/2 | Aux. .sh, ∅ | — | — | sem entrada na referência |
| turbografx | — | — | — | — | — |
| turbografxcd | — | — | — | — | — |
| uzebox | — | — | — | — | — |
| vectrex | — | — | — | — | — |
| videos | — | — | — | — | sem entrada na referência |
| virtualboy | .png 0/26, .srm 0/2, .xml 0/1, .zip 0/26 | Índice .zip; Aux. .png, .srm, .xml | — | — | .zip |
| vmu | — | — | — | — | — |
| wolf | .wolf 1/0 | — | .wolf | Scan_for_new_games.wolf | .wolf |
| wonderswan | .png 0/109, .srm 0/2, .xml 0/1, .zip 0/109 | Índice .zip; Aux. .png, .srm, .xml | — | — | .zip |
| wonderswancolor | .png 0/90, .srm 0/5, .xml 0/1, .zip 0/90 | Índice .zip; Aux. .png, .srm, .xml | — | — | .zip |
| x1 | — | — | — | — | — |
| x68000 | .2hd 0/1, .dim 0/322, .hdf 0/8, .hdm 0/1, .hds 0/2, .png 0/348, .xdf 0/13, .xml 0/1 | ROM .2hd, .dim, .hdf, .hdm, .xdf; Aux. .png, .xml | .hds | Genocide 2 (1991)(Zoom).hds | .2hd, .dim, .hdf, .hdm, .xdf |
| zx81 | — | — | — | — | — |
| zxspectrum | — | — | — | — | — |
