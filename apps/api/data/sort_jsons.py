#!/usr/bin/env python3

import json
from datetime import date
from pathlib import Path


MONTHS = {
    month: number
    for number, month in enumerate(
        ("ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"),
        1,
    )
}


def sort_draws(draws, year):
    def draw_date(indexed_draw):
        index, draw = indexed_draw
        parts = draw["fecha"].strip().lower().split("-")
        if len(parts) not in (2, 3) or parts[1] not in MONTHS:
            raise ValueError(f"fecha invalida: {draw['fecha']!r}")
        draw_year = int(parts[2]) if len(parts) == 3 else year
        if len(parts) == 2 and index == 0 and MONTHS[parts[1]] == 12:
            draw_year -= 1
        return date(draw_year, MONTHS[parts[1]], int(parts[0]))

    return [draw for _, draw in sorted(enumerate(draws), key=draw_date)]


def format_draws(draws):
    blocks = []
    for draw in draws:
        fields = list(draw.items())
        lines = [
            f"    {json.dumps(key, ensure_ascii=False)}: {json.dumps(value, ensure_ascii=False)}"
            + ("," if index < len(fields) - 1 else "")
            for index, (key, value) in enumerate(fields)
        ]
        blocks.append("  {\n" + "\n".join(lines) + "\n  }")
    return "[\n" + ",\n".join(blocks) + "\n]\n"


def main():
    data_dir = Path(__file__).parent
    sorted_files = []
    for path in data_dir.glob("[0-9][0-9][0-9][0-9].json"):
        draws = json.loads(path.read_text(encoding="utf-8"))
        if not isinstance(draws, list):
            raise ValueError(f"{path.name}: se esperaba un array JSON")
        sorted_files.append((path, sort_draws(draws, int(path.stem))))

    for path, draws in sorted_files:
        temporary = path.with_suffix(".json.tmp")
        temporary.write_text(format_draws(draws), encoding="utf-8")
        temporary.replace(path)
        print(f"Ordenado {path.name}")


if __name__ == "__main__":
    main()
