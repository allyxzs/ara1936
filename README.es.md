# ARA 1936 — Planificador Semanal de Preparación de Comidas

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1936 logo">

**Una sesión de preparación, una semana de recipientes etiquetados.**

![print](assets/print.png)

## Qué hace

Planificador local semanal de preparación de comidas: organiza las comidas de la semana en recipientes, agrega todos los ingredientes en una sola lista de compras, suma tus minutos de preparación y recibe avisos cuando una comida de nevera espera demasiados días.

- Semana de recipientes con minutos, porciones y almacenamiento por comida.
- Lista de compras agregada por ingrediente y unidad entre todas las comidas.
- Avisos de almacenamiento cuando la comida de nevera está planificada demasiado lejos: congélala.

## Demo (sin conexión, determinista)

```console
$ ./bin/ara1936 demo
ARA 1936 — Meal Prep Week Planner (demo, 2026-12-18)
- Mon · Chicken rice bowls        45 min  ok_status 45 min · 4 servings · fridge · eat in 0d
- Tue · Pasta bake                35 min  ok_status 35 min · 4 servings · fridge · eat in 1d
- Wed · Bean soup                 50 min  ok_status 50 min · 6 servings · freezer · eat in 2d
- Thu · Stir fry                  30 min  ok_status 30 min · 4 servings · fridge · eat in 3d
- Fri · Salmon trays              40 min  freeze    40 min · 4 servings · fridge · eat in 5d
- Sat · Chickpea curry            55 min  ok_status 55 min · 6 servings · freezer · eat in 6d
- Sun · Omelette prep             20 min  ok_status 20 min · 4 servings · fridge · eat in 1d
Shopping (14): beans 600g, broccoli 500g, carrot 300g, cheese 250g, chicken 1200g, chickpea 500g, eggs 8un, onion 200g, pasta 500g, potato 800g, rice 1000g, salmon 600g, spinach 200g, tomato 800g
7 meals · 275 prep minutes · 32 containers · 1 storage warning(s)
```

## Entrada de ejemplo

`exemplo/week.json`:

```json
{
  "meals": [
    {
      "day": "Mon",
      "name": "Lentil soup",
      "minutes": 40,
      "servings": 4,
      "storage": "fridge",
      "eat_in_days": 1,
      "ingredients": [
        {
          "name": "lentils",
          "qty": 400,
          "unit": "g"
        },
        {
          "name": "carrot",
          "qty": 200,
          "unit": "g"
        }
      ]
    },
    {
      "day": "Wed",
      "name": "Chicken trays",
      "minutes": 45,
      "servings": 4,
      "storage": "freezer",
      "eat_in_days": 5,
      "ingredients": [
        {
          "name": "chicken",
          "qty": 800,
          "unit": "g"
        },
        {
          "name": "potato",
          "qty": 600,
          "unit": "g"
        }
      ]
    }
  ]
}
```

## Gráfico generado por el propio código

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```sh
./bin/ara1936 demo
./bin/ara1936 prep exemplo/week.json
./bin/ara1936 grafico assets/grafico.svg
./bin/ara1936 serve   # http://127.0.0.1:19360
make check
```

## API local

| Ruta | Descripción |
|---|---|
| `GET /` | Interfaz web trilingüe (EN/PT/ES) |
| `GET /api/health` | JSON de estado |
| `GET /api/demo` | JSON de la demo determinista |
| `POST /api/prep` | Ejecuta el planificador con tu JSON |

## Pruebas

La suite de pruebas cubre el núcleo, la interfaz trilingüe (diccionarios EN/PT/ES con las mismas claves, selector de idioma guardado en `localStorage`, inglés por defecto) y los tres README enlazados entre sí.

## Privacidad

Todo se ejecuta localmente, solo en `127.0.0.1`. Sin cuentas, sin telemetría, sin red externa, sin dependencias más allá de la biblioteca estándar. Tus datos nunca salen de tu máquina.

## Límites honestos

Solo estimaciones de planificación: los tiempos y las ventanas de almacenamiento son reglas prácticas ajustables. Sigue las indicaciones oficiales de seguridad alimentaria para enfriar, refrigerar y recalentar comidas preparadas; esta herramienta no sustituye el consejo profesional.

## Licencia

MIT © 2026 allyxzs. Consulta [LICENSE](LICENSE).
