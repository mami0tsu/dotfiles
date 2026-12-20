# /// script
# requires-python = ">=3.11"
# dependencies = [
#   "jsonschema==4.26.0",
#   "skills-ref @ git+https://github.com/agentskills/agentskills.git@83021e2be457a9b6679148719c1f6074f0ad975e#subdirectory=skills-ref",
# ]
# ///

import argparse
import json
import shutil
import tempfile
from pathlib import Path
from urllib.request import urlopen


MARKETPLACE_DIR = Path(__file__).resolve().parents[1]
PLUGIN_SCHEMA = "https://agent-plugins.org/schemas/1.1.0/plugin.schema.json"
CODEX_PLUGIN_SCHEMA = "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json"
CLAUDE_METADATA_FIELDS = {
    "name",
    "displayName",
    "version",
    "description",
    "author",
    "homepage",
    "repository",
    "license",
    "keywords",
}


def read_manifest(plugin):
    return json.loads((plugin / "plugin.json").read_text(encoding="utf-8"))


def claude_manifest(manifest):
    metadata = {
        key: value for key, value in manifest.items() if key in CLAUDE_METADATA_FIELDS
    }
    return json.dumps(metadata, ensure_ascii=False, indent=2) + "\n"


def codex_manifest(plugin, manifest):
    if manifest.get("$schema") != PLUGIN_SCHEMA:
        raise ValueError(f"{plugin.name}: expected Agent Plugins 1.1.0 manifest")
    for component in ("mcp.json", "hooks.json"):
        if (plugin / component).exists():
            raise ValueError(
                f"{plugin.name}: Codex compatibility for {component} is not implemented"
            )
    compatible = {
        key: value
        for key, value in manifest.items()
        if key not in {"displayName", "privacyPolicyUrl", "termsOfServiceUrl"}
    }
    compatible["$schema"] = CODEX_PLUGIN_SCHEMA
    return compatible


def sync_manifests(plugins):
    for plugin in plugins:
        target = plugin / ".claude-plugin/plugin.json"
        generated = claude_manifest(read_manifest(plugin))
        if target.is_file() and target.read_text(encoding="utf-8") == generated:
            continue
        target.parent.mkdir(exist_ok=True)
        target.write_text(generated, encoding="utf-8")
        print(f"Generated {target.relative_to(MARKETPLACE_DIR)}")


def prepare_codex_marketplace(plugins):
    generated = MARKETPLACE_DIR / ".generated"
    generated.mkdir(exist_ok=True)
    destination = generated / "codex"

    with tempfile.TemporaryDirectory(dir=generated) as staging_dir:
        staging = Path(staging_dir) / "marketplace"
        catalog = Path(".agents/plugins/marketplace.json")
        (staging / catalog.parent).mkdir(parents=True)
        shutil.copy2(MARKETPLACE_DIR / catalog, staging / catalog)

        for plugin in plugins:
            target = staging / "plugins" / plugin.name
            manifest = codex_manifest(plugin, read_manifest(plugin))
            shutil.copytree(plugin, target, symlinks=True)
            manifest_path = target / "plugin.json"
            manifest_path.unlink()
            manifest_path.write_text(
                json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
            )

        previous = Path(staging_dir) / "previous"
        if destination.exists():
            destination.rename(previous)
        try:
            staging.rename(destination)
        except OSError:
            if previous.exists():
                previous.rename(destination)
            raise

    print(f"Generated {destination.relative_to(MARKETPLACE_DIR)}")


def schema_validator(identifier):
    from jsonschema import Draft202012Validator

    with urlopen(identifier, timeout=30) as response:
        schema = json.load(response)
    if schema.get("$id") != identifier:
        raise ValueError(f"Unexpected schema identifier for {identifier}")
    Draft202012Validator.check_schema(schema)
    return Draft202012Validator(schema)


def validate_plugins(plugins):
    from skills_ref.validator import validate as validate_skill

    validator = schema_validator(PLUGIN_SCHEMA)
    codex_validator = schema_validator(CODEX_PLUGIN_SCHEMA)

    errors = []
    for plugin in plugins:
        manifest = read_manifest(plugin)
        manifest_path = (plugin / "plugin.json").relative_to(MARKETPLACE_DIR)
        manifest_errors = list(validator.iter_errors(manifest))
        for error in manifest_errors:
            errors.append(f"{manifest_path}: {error.message}")

        if manifest_errors:
            continue
        for error in codex_validator.iter_errors(codex_manifest(plugin, manifest)):
            errors.append(f"{manifest_path} (Codex compatibility): {error.message}")

        target = plugin / ".claude-plugin/plugin.json"
        if (
            not target.is_file()
            or target.read_text(encoding="utf-8") != claude_manifest(manifest)
        ):
            errors.append(
                f"{target.relative_to(MARKETPLACE_DIR)} is out of date. "
                "Run task agent-plugins:sync-manifests."
            )

        for skill in sorted((plugin / "skills").glob("*/SKILL.md")):
            for error in validate_skill(skill.parent):
                errors.append(f"{skill.relative_to(MARKETPLACE_DIR)}: {error}")

    if errors:
        print("\n".join(errors))
        return 1
    print("Agent Plugins manifests, Codex and Claude Code compatibility, and skills are valid.")
    return 0


def main():
    parser = argparse.ArgumentParser(description="Manage Agent Plugins manifests.")
    parser.add_argument("command", choices=("sync", "prepare-codex", "validate"))
    args = parser.parse_args()
    plugins = sorted(
        path for path in (MARKETPLACE_DIR / "plugins").iterdir() if path.is_dir()
    )
    if args.command == "sync":
        sync_manifests(plugins)
        return 0
    if args.command == "prepare-codex":
        prepare_codex_marketplace(plugins)
        return 0
    return validate_plugins(plugins)


if __name__ == "__main__":
    raise SystemExit(main())
