"""Regenerate the website master-trait ID to save 3007 hash map.

The input directory contains one ``pl####-master.json`` file per character
from relink.cleista.cc/data/gamedata/master-traits. ``localized`` is the
zh-CN skillboard table extracted from the same game data version as
``skillboard_nodes.json``.
"""

import argparse
import glob
import json
import os
import re

BOARD_OFFSETS = {
    "SB_DEF": {"rank1": 0x0A, "rank2": 0x14, "rank3": 0x1E, "EX": 0x32},
    "SB_ATK": {"rank1": 0x6E, "rank2": 0x78, "rank3": 0x82, "EX": 0x96},
    "SB_LIMIT": {"rank1": 0xD2, "rank2": 0xDC, "rank3": 0xE6, "EX": 0xFA},
}
GROUP_IDS = {
    "rank1": "68DE92AC",
    "rank2": "A96D9EBC",
    "rank3": "4A5DDC7B",
    "EX": "3B99904D",
}


def normalize(text: str, strip_numbers: bool = False) -> str:
    text = (text or "").replace("％", "%").replace("／", "/")
    text = re.sub(r"\s+", "", text)
    if strip_numbers:
        text = re.sub(r"\{[^}]+\}|\d+", "", text)
    return text


def website_suffix(character: str, node: dict) -> str:
    offset = BOARD_OFFSETS[node["board"]][node["group"]]
    suffix = offset + node["row"] * 2 + node["col"]
    return f"{character}_{suffix:04x}"


def candidates_for(node: dict, text: str, local_nodes: list[dict]) -> list[dict]:
    same_branch = [
        item
        for item in local_nodes
        if item["cat"] == node["board"]
        and item["grp"] == GROUP_IDS[node["group"]]
    ]
    exact = [item for item in same_branch if normalize(item.get("desc", "")) == normalize(text)]
    if exact:
        return exact
    return [
        item
        for item in same_branch
        if normalize(item.get("desc", ""), True) == normalize(text, True)
    ]


def build_map(nodes_path: str, localized_path: str, master_traits_dir: str) -> dict:
    localized = json.load(open(localized_path, encoding="utf-8"))
    nodes = json.load(open(nodes_path, encoding="utf-8"))["nodes"]
    nodes_by_character: dict[str, list[dict]] = {}
    for node in nodes:
        nodes_by_character.setdefault(node["char"].lower(), []).append(node)

    result: dict[str, dict[str, str]] = {}
    total = 0
    paths = sorted(glob.glob(os.path.join(master_traits_dir, "pl*-master.json")))
    for path in paths:
        character = os.path.basename(path).split("-")[0].lower()
        remote_nodes = json.load(open(path, encoding="utf-8"))
        local_nodes = nodes_by_character.get(character, [])
        entries = []
        for remote_id, remote_node in remote_nodes.items():
            if remote_node.get("cost") != 50:
                continue
            key = website_suffix(character, remote_node)
            text = localized.get(key, {}).get("text", "")
            candidates = candidates_for(remote_node, text, local_nodes)
            # This one node has a text-table entry that was absent from the
            # extracted localized catalog. Its saved node is still known.
            if not candidates and character == "pl1200" and remote_id == "5458f3ea":
                candidates = [node for node in local_nodes if node["hash"] == "F2D81718"]
            if not candidates:
                raise RuntimeError(f"no mapping {character} {remote_id} {key}: {text}")
            entries.append((remote_id, candidates))

        # Repeated effects occur in multiple cells. Keep each saved hash unique
        # while retaining a deterministic mapping when descriptions are equal.
        used: set[str] = set()
        mapped: dict[str, str] = {}
        for remote_id, candidates in sorted(entries):
            candidates = sorted(candidates, key=lambda item: item["hash"])
            chosen = next((node for node in candidates if node["hash"] not in used), None)
            if chosen is None:
                raise RuntimeError(f"candidate exhaustion {character} {remote_id}")
            used.add(chosen["hash"])
            mapped[remote_id] = chosen["hash"]
            total += 1
        result[character] = mapped

    print(f"wrote {total} nodes for {len(result)} characters")
    return result


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--nodes", required=True, help="skillboard_nodes.json")
    parser.add_argument("--localized", required=True, help="zh-CN skillboard.json")
    parser.add_argument("--master-traits-dir", required=True, help="directory of pl####-master.json files")
    parser.add_argument("--output", required=True, help="output JSON path")
    args = parser.parse_args()
    payload = {
        "version": 1,
        "source": "relink.cleista.cc master-traits + GBFR 2.0.2 skillboard nodes",
        "nodes": build_map(args.nodes, args.localized, args.master_traits_dir),
    }
    with open(args.output, "w", encoding="utf-8") as output:
        json.dump(payload, output, ensure_ascii=False, indent=2)
        output.write("\n")


if __name__ == "__main__":
    main()
