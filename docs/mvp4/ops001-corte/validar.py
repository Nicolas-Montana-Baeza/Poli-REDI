#!/usr/bin/env python3
"""Conciliación documental OPS-001; no modifica sistemas."""
import csv
import sys
from datetime import datetime
from pathlib import Path

base = Path(__file__).resolve().parent
errors = []


def read_csv(name):
    path = base / name
    with path.open(encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))


def date(value, label):
    try:
        result = datetime.fromisoformat(value)
        if result.tzinfo is None or result.utcoffset() is None:
            raise ValueError("sin offset horario")
        return result
    except ValueError as exc:
        errors.append(f"{label}: fecha inválida ({exc})")
        return None


calendars = read_csv("calendarios.csv")
records = read_csv("reservas.csv")

if not calendars:
    errors.append("Falta inventario de calendarios")

if not records:
    errors.append(
        "Falta exportación de reservas; si no existen "
        "reservas futuras, documentar esa constatación"
    )

mapping = {}

for n, row in enumerate(calendars, 2):
    cid = row["calendar_id"].strip()
    rid = row["resource_id"].strip()

    if not cid or not rid:
        errors.append(f"calendarios.csv:{n}: mapeo incompleto")

    if cid in mapping:
        errors.append(f"calendarios.csv:{n}: calendario duplicado")

    mapping[cid] = rid

items = []
seen = set()

for n, row in enumerate(records, 2):
    source = row["source"].strip().upper()
    record_id = row["id"].strip()
    calendar_id = row["calendar_id"].strip()
    resource_id = row["resource_id"].strip()
    active = row["active"].strip().lower()
    paired = row["paired_id"].strip()

    label = f"reservas.csv:{n}"

    if source not in ("LEGACY", "POLIREDI"):
        errors.append(f"{label}: origen desconocido")
        continue

    if not record_id:
        errors.append(f"{label}: identificador ausente")

    key = (source, record_id)
    if key in seen:
        errors.append(f"{label}: identificador duplicado")
    seen.add(key)

    if active not in ("yes", "no"):
        errors.append(f"{label}: active debe ser yes/no")

    if not row["evidence"].strip():
        errors.append(f"{label}: falta referencia de evidencia")

    if source == "LEGACY":
        if calendar_id not in mapping:
            errors.append(f"{label}: calendario sin mapeo")
        resolved_resource = mapping.get(calendar_id, "")

        if resource_id and resource_id != resolved_resource:
            errors.append(f"{label}: recurso no coincide")

        resource_id = resolved_resource

        if active == "yes" and not paired:
            errors.append(
                f"{label}: reserva futura activa sin "
                "reserva Poli-REDI asociada"
            )
    else:
        if not resource_id:
            errors.append(f"{label}: recurso ausente")
        if paired:
            errors.append(
                f"{label}: paired_id reservado para LEGACY"
            )

    start = date(row["start_at"].strip(), label)
    end = date(row["end_at"].strip(), label)

    if start and end and start >= end:
        errors.append(f"{label}: intervalo inválido")

    items.append({
        "source": source,
        "id": record_id,
        "resource": resource_id,
        "start": start,
        "end": end,
        "active": active == "yes",
        "paired": paired,
    })

poliredi = {
    item["id"]: item
    for item in items
    if item["source"] == "POLIREDI"
}

for item in items:
    if item["source"] != "LEGACY" or not item["active"]:
        continue

    partner = poliredi.get(item["paired"])

    if partner is None or not partner["active"]:
        errors.append(
            f"LEGACY {item['id']}: reserva asociada ausente"
        )
        continue

    if (
        item["resource"] != partner["resource"]
        or item["start"] != partner["start"]
        or item["end"] != partner["end"]
    ):
        errors.append(
            f"LEGACY {item['id']}: migración no coincide"
        )

active_items = [
    item for item in items
    if item["active"]
    and item["start"] is not None
    and item["end"] is not None
]

for i, left in enumerate(active_items):
    for right in active_items[i + 1:]:
        if left["resource"] != right["resource"]:
            continue

        if not (
            left["start"] < right["end"]
            and right["start"] < left["end"]
        ):
            continue

        paired = (
            left["source"] == "LEGACY"
            and right["source"] == "POLIREDI"
            and left["paired"] == right["id"]
        ) or (
            right["source"] == "LEGACY"
            and left["source"] == "POLIREDI"
            and right["paired"] == left["id"]
        )

        if not paired:
            errors.append(
                "SOLAPAMIENTO: "
                f"{left['source']}:{left['id']} / "
                f"{right['source']}:{right['id']} "
                f"en recurso {left['resource']}"
            )

print("=== OPS-001: CONCILIACION ===")
print(f"Calendarios: {len(calendars)}")
print(f"Reservas exportadas: {len(records)}")
print(f"Incidencias: {len(errors)}")

for error in errors:
    print("BLOQUEANTE:", error)

if errors:
    print("NO-GO: reconciliación incompleta")
    sys.exit(1)

print("PASS: consistencia documental de los CSV")
print("PENDIENTE: verificar exportación completa y aprobación")
print("PENDIENTE: confirmar corte operativo institucional")
