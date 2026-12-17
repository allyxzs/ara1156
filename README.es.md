<p align="center"><img src="assets/demo.gif" alt="ARA 1156 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1156 logo" width="120"></p>

# ARA 1156 — Guía de Niños

**Orientación en lenguaje sencillo sobre niños, por edad y tema, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1156/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1156 responde preguntas de quienes cuidan (`idade_meses`, `tema`, `urgencia` 1-5) con orientación en lenguaje sencillo. Cada pregunta se asigna a una franja de edad — bebé (0-11 meses), primera infancia (12-35), preescolar (36-71), escolar (72-143) o adolescente (144-215) — y a la orientación de su tema: sueño, alimentación, juego, escuela, seguridad o emociones. Las respuestas vuelven ordenadas por prioridad (mayor urgencia primero, luego el niño más pequeño), con el conteo de preguntas urgentes (urgencia 4-5). Edades, temas o urgencias no válidos se rechazan con un error claro.

- Héroe de olas turquesa con una tarjeta-boya por tema, sobre olas SVG en capas
- Orientación para las 30 combinaciones tema × franja de edad, en lenguaje sencillo
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada; CLI `--lang en|pt|es`
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1156](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Go, solo biblioteca estándar; el lanzador `bin/ara1156` lo compila.

```bash
./bin/ara1156 demo
./bin/ara1156 demo --lang es
./bin/ara1156 guide exemplo/perguntas.json
./bin/ara1156 grafico assets/grafico.svg
./bin/ara1156 serve   # http://127.0.0.1:11560
make check
```

## Demo determinista

```text
ARA 1156 — Guía de Niños (demo, 2026-12-17)
1. [Seguridad · 20 meses · urgencia 5/5] Puertas en escaleras, medicamentos y limpieza bajo llave, mano dada cerca de la calle y casco en juguetes con ruedas.
2. [Emociones · 54 meses · urgencia 5/5] Nombra los sentimientos en voz alta, ofrece un rincón de calma, elogia la amabilidad y mantén límites constantes.
3. [Sueño · 8 meses · urgencia 4/5] Mantén la misma rutina tranquila para dormir y acuesta al bebé siempre boca arriba, en cuna vacía.
Preguntas: 7 · Urgentes (4-5): 4
```

## Ejemplo de entrada

Mira [`exemplo/perguntas.json`](exemplo/perguntas.json): datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Temas: `sleep|food|play|school|safety|emotions`.

```json
{"perguntas": [{"idade_meses": 8, "tema": "sleep", "urgencia": 4}]}
```

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1156","porta":11560}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/guide` | orienta `{"perguntas":[{"idade_meses":8,"tema":"sleep","urgencia":4}]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1:11560`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage` (`ara1156-lang`).

## Límites honestos

Solo información general en lenguaje sencillo. **No** sustituye a un pediatra ni a otro profesional cualificado, y no diagnostica ni trata nada. Si el niño parece enfermo, se lastima o estás preocupado, busca atención profesional sin demora.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
