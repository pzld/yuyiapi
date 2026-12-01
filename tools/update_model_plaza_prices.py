"""Refresh YuYi's public model prices from Wand's public model catalog."""

import json
import re
from decimal import Decimal
from pathlib import Path
from urllib.request import urlopen


SOURCE = "https://wandapi.ai/zh/models"
RETAIL_MULTIPLIER = Decimal("2.2")
YUAN_PER_CREDIT = Decimal("1")
CATALOG_PATH = (
    Path(__file__).resolve().parents[1]
    / "backend/internal/service/yuyiPricingCatalog.json"
)


def load_upstream_models():
    with urlopen(SOURCE, timeout=20) as response:
        page = response.read().decode()
    chunks = re.findall(r'self\.__next_f\.push\(\[1,("(?:[^"\\]|\\.)*")\]\)', page)
    payload = "".join(json.loads(chunk) for chunk in chunks)
    marker = '"initial":{"channels":'
    start = payload.index(marker) + len('"initial":')
    data, _ = json.JSONDecoder(parse_float=Decimal).raw_decode(payload[start:])
    return {model["canonicalName"]: model for model in data["list"]}


def main():
    catalog = json.loads(CATALOG_PATH.read_text(encoding="utf-8"), parse_float=Decimal)
    upstream_models = load_upstream_models()
    yuan_per_billing_dollar = Decimal(catalog["yuanPerBillingDollar"])
    for model in catalog["models"]:
        upstream = upstream_models[model["id"]]
        multiplier = Decimal(upstream["priceMultiplier"])
        if not multiplier.is_finite() or multiplier <= 0:
            raise ValueError(f"Invalid upstream price multiplier for {model['id']}")
        if {charge["type"] for charge in model["charges"]} != upstream["charges"].keys():
            raise ValueError(f"Upstream pricing items changed for {model['id']}")
        for charge in model["charges"]:
            source_charge = upstream["charges"][charge["type"]]
            if charge["unit"] != source_charge["unit"]:
                raise ValueError(f"Pricing unit changed for {model['id']} {charge['type']}")
            base_price = Decimal(source_charge["price"])
            if not base_price.is_finite() or base_price < 0:
                raise ValueError(f"Invalid upstream price for {model['id']} {charge['type']}")
            cost_yuan = base_price * multiplier * YUAN_PER_CREDIT
            charge["billing"] = {
                "base": float(base_price),
                "sale": float(cost_yuan * RETAIL_MULTIPLIER / yuan_per_billing_dollar),
            }

    # Keep one line per charge so price changes are easy to review.
    contents = json.dumps(catalog, ensure_ascii=False, indent=2)
    contents = re.sub(
        r'        \{\n          "type": .*?\n        \}',
        lambda match: "        " + json.dumps(json.loads(match[0]), ensure_ascii=False),
        contents,
        flags=re.DOTALL,
    )
    CATALOG_PATH.write_text(contents + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
