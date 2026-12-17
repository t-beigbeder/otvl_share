import csv
import pathlib
import sys
import datetime as dt


def _usage():
    # python csvhc2inv.py <csv_file> <hash_file> <inv_file> <prefix> FullFilePath LastModified SizeMB 1000000
    sys.stderr.write(
        "usage: csvhc2inv.py <csv_file> <hash_file> <inv_file> <prefix> <colRelPath> <colLastModified> <colSize> <size_mul>\n"
    )
    sys.exit(-1)


def _hload(hfn):
    res = {}
    with open(hfn) as hfd:
        for line in hfd:
            cols = line.split()
            if len(cols) != 2:
                raise Exception(f"bad line in {hfn} file: {line}")
            res[cols[1]] = cols[0]
    return res


def _c_ix(header, crp, clm, csz):
    rpx, lmx, szx = -1, -1, -1
    ix = 0
    for col in header:
        if col == crp:
            rpx = ix
        elif col == clm:
            lmx = ix
        elif col == csz:
            szx = ix
        ix += 1
    if rpx == -1:
        raise Exception(f"no col for relPath {crp} in header {header}")
    if lmx == -1:
        raise Exception(f"no col for lastMod {clm} in header {header}")
    if szx == -1:
        raise Exception(f"no col for size {csz} in header {header}")
    return rpx, lmx, szx


def _upd_missd(pfx: str, miss_dirs: dict, path: str):
    for pp in pathlib.Path(path).parents:
        miss_dirs[str(pp)] = True


def _to_inv(hs, crd, ifd, pfx, crp, clm, csz, szm, ext):
    known_paths = dict()
    cols_read = False
    rp_ix, lm_ix, sz_ix = -1, -1, -1
    for line in crd:
        if not cols_read:
            cols_read = True
            rp_ix, lm_ix, sz_ix = _c_ix(line, crp, clm, csz)
            ifd.write(f"relPath,isDir,size,mTime,isSymLink,symLinkTarget,{ext}\n")
            continue
        path = line[rp_ix]
        known_paths[path] = True
        rel_path = path[len(pfx):] if path.startswith(pfx) else path
        lm = "T".join(line[lm_ix].split()) + "Z"
        # RFC3339: 2026-12-04T06:35:28Z
        hc = hs.get(rel_path, "")
        ifd.write(f"{rel_path},0,{int(float(line[sz_ix])*int(szm))},{lm},0,,{hc}\n")

    lm = dt.datetime.strftime(dt.datetime.fromtimestamp(0), "%Y-%m-%dT%H:%M:%SZ")
    root = pfx[:-1] if len(pfx) else ""
    sys.stderr.write(f"root: {root}\n")
    known_dirs = {root: True}
    for path in known_paths:
        for pp in pathlib.Path(path).parents:
            spp = str(pp)
            if spp == root:
                break
            if spp in known_paths or spp in known_dirs:
                continue
            known_dirs[spp] = True
            rel_path = spp[len(pfx):] if spp.startswith(pfx) else spp
            ifd.write(f"{rel_path},1,0,{lm},0,,\n")
    ifd.write(f",1,0,{lm},0,,\n")


def main():
    if len(sys.argv) != 9:
        _usage()
    cfn, hfn, ifn, pfx, crp, clm, csz, szm = sys.argv[1:]
    hs = _hload(hfn)
    ext = pathlib.Path(hfn).suffix
    if len(ext):
        ext = ext[1:]
    with open(cfn) as cfd:
        crd = csv.reader(cfd)
        with open(ifn, "w") as ifd:
            _to_inv(hs, crd, ifd, pfx, crp, clm, csz, szm, ext)


if __name__ == "__main__":
    main()
