import os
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
    if len(sys.argv) != 9:
        _usage()
    root, cfn, hfn, pfx, crp, clm, csz, szm = sys.argv[1:]
    fszm = float(szm)
    for path, dns, fns in os.walk(root):
        sys.stderr.write(f"path {path}, dns {len(dns)} fns {len(fns)}\n")
        for fn in fns:
            fp = f"{path}/{fn}"
            sr = os.stat(fp, follow_symlinks=False)
            isl = stat.S_ISLNK(sr.st_mode)
            sz = sr.st_size
            lmt = sr.st_mtime
            slmt = dt.datetime.strftime(dt.datetime.fromtimestamp(lmt), '%Y-%m-%d %H:%M:%S')
            sys.stderr.write(f"\tfp {fp} isl {isl} size {sz/fszm} lmt {slmt}\n")
            if isl:
                continue
            


if __name__ == "__main__":
    main()
