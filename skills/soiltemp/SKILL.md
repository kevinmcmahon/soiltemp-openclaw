---
name: soiltemp
description: Get the latest soil temperature by US ZIP code as JSON using the local soiltemp CLI.
---

# Soil Temperature

Use this skill when the user wants soil temperature data for a US ZIP code.

## Behavior

- Extract a 5-digit US ZIP code from the user's request.
- If no ZIP code is present, ask for one.
- Run the local CLI with bash:
  - `soiltemp -zip 60201`
  - or `soiltemp -zip 60201 -unit c`
- Return the JSON output directly.
- Do not paraphrase the JSON unless the user explicitly asks for explanation.
- Do not guess a ZIP code.
- If the command returns an error JSON object, show that JSON and briefly explain the failure.

## Notes

- Default to Fahrenheit unless the user asks for Celsius.
- Treat the CLI output as the source of truth.

