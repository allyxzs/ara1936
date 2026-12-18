# ARA 1936 — Planejador Semanal de Marmitas

[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1936 logo">

**Uma sessão de preparo, uma semana de potes etiquetados.**

![print](assets/print.png)

## O que faz

Planejador local semanal de marmitas: organize as refeições da semana em potes, agregue todos os ingredientes numa lista de compras única, some os minutos de preparo e receba aviso quando uma refeição de geladeira espera dias demais.

- Semana de potes com minutos, porções e armazenamento por refeição.
- Lista de compras agregada por ingrediente e unidade entre todas as refeições.
- Avisos de armazenamento quando a refeição de geladeira está planejada para longe demais — congele.

## Demo (offline, determinística)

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

## Entrada de exemplo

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

## Gráfico gerado pelo próprio código

![grafico](assets/grafico.svg)

## Como rodar

```sh
./bin/ara1936 demo
./bin/ara1936 prep exemplo/week.json
./bin/ara1936 grafico assets/grafico.svg
./bin/ara1936 serve   # http://127.0.0.1:19360
make check
```

## API local

| Rota | Descrição |
|---|---|
| `GET /` | Interface web trilíngue (EN/PT/ES) |
| `GET /api/health` | JSON de saúde |
| `GET /api/demo` | JSON da demo determinística |
| `POST /api/prep` | Roda o planejador no seu JSON |

## Testes

A suíte de testes cobre o núcleo, a interface trilíngue (dicionários EN/PT/ES com as mesmas chaves, seletor de idioma salvo em `localStorage`, inglês por padrão) e os três READMEs linkados entre si.

## Privacidade

Tudo roda localmente, só em `127.0.0.1`. Sem contas, sem telemetria, sem rede externa, sem dependências além da biblioteca padrão. Seus dados nunca saem da sua máquina.

## Limites honestos

Apenas estimativas de planejamento: tempos de preparo e janelas de armazenamento são regras práticas ajustáveis. Siga as orientações oficiais de segurança alimentar para resfriar, refrigerar e reaquecer refeições prontas; esta ferramenta não substitui orientação profissional.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
