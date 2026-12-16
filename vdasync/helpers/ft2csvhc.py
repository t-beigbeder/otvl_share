import hashlib
import os
from re import I
import sys
import stat
import datetime as dt


def _usage():
    # python ft2csvhc.py <root> <csv_file> <hash_file> <prefix> FullFilePath LastModified SizeMB 1000000
    sys.stderr.write(
        "usage: ft2csvhc.py <root> <csv_file> <hash_file> <prefix> <colRelPath> <colLastModified> <colSize> <size_mul>\n"
    )
    sys.exit(-1)


def main():
    debug = False
    if len(sys.argv) != 9:
        _usage()
    root, cfn, hfn, pfx, crp, clm, csz, szm = sys.argv[1:]
    fszm = float(szm)
    csvf = open(cfn, "w")
    csvf.write(f"{crp},{clm},{csz}\n")
    hshf = open(hfn, "w")
    for path, dns, fns in os.walk(root):
        if debug:
            sys.stderr.write(f"path {path}, dns {len(dns)} fns {len(fns)}\n")
        for fn in fns:
            fp = f"{path}/{fn}"
            rfp = fp
            if path.startswith(pfx):
                rfp = f"{path[len(pfx):]}/{fn}"
            sr = os.stat(fp, follow_symlinks=False)
            isr = stat.S_ISREG(sr.st_mode)
            sz = sr.st_size
            lmt = sr.st_mtime
            slmt = dt.datetime.strftime(dt.datetime.fromtimestamp(lmt), '%Y-%m-%d %H:%M:%S')
            if not isr:
                if debug:
                    sys.stderr.write(f"\tfp {fp} size {sz/fszm} lmt {slmt}\n")
                continue
            h = hashlib.md5()
            with open(fp, "rb") as df:
                while True:
                    bs = df.read(32768)
                    if not bs:
                        break
                    h.update(bs)
            csvf.write(f"{fp},{slmt},{sz/fszm:.6f}\n")
            if debug:
                sys.stderr.write(f"{fp},{slmt},{sz/fszm:.6f}\n")
            hshf.write(f"{h.hexdigest()} {rfp}\n")
            if debug:
                sys.stdout.write(f"{h.hexdigest()} {rfp}\n")
    csvf.close()
    hshf.close()


if __name__ == "__main__":
    main()
