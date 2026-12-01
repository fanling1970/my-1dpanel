#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
CRLF/LF 自适应、幂等的 i18n 片段合并脚本。

与旧版差异：保留文件原有换行符（dev-v3 的 zh.ts/en.ts 是 CRLF），
不会把整份文件的行尾改写成 LF，因此 git diff 只有真正新增的行。

用法: python3 patch-i18n-crlf.py <lang_modules_dir>
"""
import io, os, sys

ZH_MENU = [
    "        dpanel: 'DPanel 容器',",
    "        containerPro: '容器 PRO',",
]
ZH_BLOCK = """    containerPro: {
        running: '运行中',
        stopped: '已停止',
        total: '总计',
        searchPlaceholder: '按名称或镜像搜索',
        allState: '全部状态',
        name: '名称',
        state: '状态',
        image: '镜像',
        ports: '端口',
        cpu: 'CPU',
        memory: '内存',
        actions: '操作',
        start: '启动',
        stop: '停止',
        restart: '重启',
    },""".split("\n")

EN_MENU = [
    "        dpanel: 'DPanel Tools',",
    "        containerPro: 'Container PRO',",
]
EN_BLOCK = """    containerPro: {
        running: 'Running',
        stopped: 'Stopped',
        total: 'Total',
        searchPlaceholder: 'Search by name or image',
        allState: 'All states',
        name: 'Name',
        state: 'State',
        image: 'Image',
        ports: 'Ports',
        cpu: 'CPU',
        memory: 'Memory',
        actions: 'Actions',
        start: 'Start',
        stop: 'Stop',
        restart: 'Restart',
    },""".split("\n")


def detect_eol(raw):
    return "\r\n" if b"\r\n" in raw[:65536] else "\n"


def patch(path, menu_add, block):
    with open(path, "rb") as fb:
        raw = fb.read()
    eol = detect_eol(raw)

    # newline="" -> 行尾原样保留在字符串里
    with io.open(path, "r", encoding="utf-8", newline="") as f:
        lines = f.readlines()

    def bare(l):
        return l[:-2] if l.endswith("\r\n") else (l[:-1] if l.endswith("\n") else l)

    changed = []

    # 1) menu 段：在 menu 内的 "        container: '..." 之后插入两个 key
    try:
        menu_idx = next(i for i, l in enumerate(lines) if bare(l) == "    menu: {")
        cont_idx = next(i for i, l in enumerate(lines)
                        if i > menu_idx and bare(l).startswith("        container: '"))
        window = "".join(bare(l) for l in lines[cont_idx:cont_idx + 4])
        if "dpanel:" not in window or "containerPro:" not in window:
            ins = [m + eol for m in menu_add]
            lines[cont_idx + 1:cont_idx + 1] = ins
            changed.append("menu keys after line %d" % (cont_idx + 1))
    except StopIteration:
        print("  ! menu anchor not found, skipped")

    # 2) 顶层 containerPro 段
    if not any(bare(l) == "    containerPro: {" for l in lines):
        try:
            top_idx = next(i for i, l in enumerate(lines) if bare(l) == "    container: {")
            lines[top_idx:top_idx] = [b + eol for b in block]
            changed.append("containerPro block before line %d" % (top_idx + 1))
        except StopIteration:
            print("  ! top-level container anchor not found, skipped")

    if changed:
        with io.open(path, "w", encoding="utf-8", newline="") as f:
            f.writelines(lines)
        print("patched %s [eol=%s]: %s" % (os.path.basename(path),
                                           "CRLF" if eol == "\r\n" else "LF",
                                           "; ".join(changed)))
    else:
        print("skip  %s: already patched" % os.path.basename(path))


def main():
    base = sys.argv[1] if len(sys.argv) > 1 else "frontend/src/lang/modules"
    for name, menu, block in (("zh.ts", ZH_MENU, ZH_BLOCK), ("en.ts", EN_MENU, EN_BLOCK)):
        p = os.path.join(base, name)
        if not os.path.exists(p):
            print("missing: %s" % p)
            continue
        patch(p, menu, block)


if __name__ == "__main__":
    main()
