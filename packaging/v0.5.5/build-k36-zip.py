"""Package an already-built K36 executable and its self-contained installer."""
from hashlib import sha256
from pathlib import Path
from sys import argv
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

binary, output = map(Path, argv[1:])
data = binary.read_bytes()
if data[:6] != b"\x7fELF\x02\x01" or int.from_bytes(data[18:20], "little") != 183:
    raise SystemExit("O payload precisa ser ELF AArch64.")
here = Path(__file__).resolve().parent
launcher = (here.parents[1] / "scripts/stark-k36-ports.sh").read_text().rstrip()
installer = (here / "k36-install.sh.in").read_text()
installer = installer.replace("@SHA256@", sha256(data).hexdigest()).replace("@LAUNCHER@", launcher)
installer = installer.replace("@REFRESH_WORKER@", (here / "refresh-ports.sh").read_text().rstrip())
with ZipFile(output, "w") as archive:
    for name, contents in (("Instalar Stark Manager.sh", installer.encode()), ("stark", data)):
        entry = ZipInfo(name)
        entry.create_system = 3
        entry.external_attr = 0o100755 << 16
        archive.writestr(entry, contents, compress_type=ZIP_DEFLATED)
