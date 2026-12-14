# CAPEX e classificação por volume — MEX Energia

**Data de referência:** 2026-12-14  
**Status atual:** UNVERIFIED — sem estimativa de CAPEX verificável no repositório.

## Classificação

Não é tecnicamente defensável atribuir porte de CAPEX ao projeto com os artefatos atuais. O README descreve a unidade e o fluxo FEL, mas não contém escopo de ativo fechado, capacidade aprovada, localização definida, base de custos, cotações, contingência ou cronograma de desembolso. Portanto:
- CAPEX atual: **não quantificado**;
- classe por volume: **UNVERIFIED**;
- classe de estimativa AACE: **UNVERIFIED**;
- FEL atual: **UNVERIFIED**.

A classificação aplica-se ao projeto/ativo individual, não à unidade de negócio abstrata.

## Bandas internas de triagem (não são norma AACE, IFRS ou benchmark de mercado)

| CAPEX total do projeto (BRL) | Classe interna |
|---:|---|
| até R$ 10 milhões | SMALL |
| acima de R$ 10m até R$ 50m | MEDIUM |
| acima de R$ 50m até R$ 250m | LARGE |
| acima de R$ 250m | STRATEGIC |
| sem estimativa aprovada e rastreável | UNVERIFIED |

As bandas são convenção de governança para triagem do portfólio. Não substituem estimate class AACE, faixa de precisão, maturidade FEL ou decisão de investimento. Usar CAPEX total na mesma data-base, moeda e perímetro; declarar contingência, impostos, owner's costs, escalonamento, câmbio e exclusões.

## Evidência mínima para classificar

1. WBS e escopo/basis of design aprovados;
2. CAPEX por pacote/WBS, quantidades, preços e fonte de cada premissa;
3. data-base, moeda, impostos, contingência, escalonamento e exclusões;
4. cronograma de desembolso e curva S;
5. estimate class e faixa de precisão justificadas;
6. revisão independente e aprovação humana do gate.

## Registro machine-readable

A fonte de verdade para o CI é [governance/fel-capex.json](../governance/fel-capex.json). Atualizar o valor somente com evidência versionada e referência verificável. O verificador bloqueia PASS sem evidência e bloqueia aprovação de investimento/execução sem aprovador humano e referência de decisão.

## Responsabilidade

MEX Energia prepara a estimativa e evidências técnicas. MEX Capital consolida, desafia premissas e controla fontes/financiamento. A aprovação de investimento permanece com a autoridade societária competente.
