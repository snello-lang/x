# Test data

`entities.json` is the HTML Standard's table of named character references, as the WHATWG publishes it at https://html.spec.whatwg.org/entities.json, unchanged. It is © WHATWG (Apple, Google, Mozilla, Microsoft) and licensed under the Creative Commons Attribution 4.0 International License, https://creativecommons.org/licenses/by/4.0/.

The program in `generate/` writes `table.snello` from it, and the tests decode every entry of it. To update it, replace the file with the Standard's current one and run `snello run ./generate` in `html/`.
