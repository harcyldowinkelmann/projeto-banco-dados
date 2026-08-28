# TechSaúde Dourados

Sistema centralizado para rastreamento de suprimentos e gerenciamento do fluxo de dispensação na rede de Unidades Básicas de Saúde (UBS). Projeto acadêmico desenvolvido para a disciplina de Projeto de Banco de Dados.

## Visão Geral do Sistema

O **TechSaúde Dourados** resolve a necessidade de controle logístico e auditoria em tempo real na rede municipal de saúde. O sistema gerencia as entradas e saídas físicas de suprimentos (medicamentos e insumos) através do registro de dispensações atreladas a lotes específicos, garantindo a rastreabilidade por data de validade, paciente, médico prescritor e funcionário responsável pela operação.

### Objetivos Principais
*   Manter um catálogo padronizado da Relação Municipal de Suprimentos Essenciais.
*   Controlar o armazenamento físico por unidade (UBS).
*   Rastrear o abatimento de estoque vinculando-o diretamente à dispensação.
*   Auditar transações operacionais isolando as responsabilidades (Quem registrou, quem prescreveu, quem recebeu e o que foi entregue).

## Modelo de Dados (Conceitual)

O sistema baseia-se nas seguintes entidades centrais:
*   **Gestão:** UBS, Funcionário.
*   **Catálogo e Estoque:** Suprimento, Fornecedor, Lote.
*   **Atendimento:** Paciente, Médico.
*   **Transacional:** Dispensação, Item de Dispensação.

> O Diagrama Entidade-Relacionamento e os scripts SQL de implementação do banco de dados estarão localizados no diretório `/database` à medida que o projeto evoluir pelas etapas de normalização e projeto físico.

## Stack Tecnológica Prevista

*   **Banco de Dados:** (A definir - Ex: PostgreSQL / MySQL)
*   **Backend:** Golang (A definir)
*   **Frontend:** Vue.js (A definir)

## Configuração do Ambiente

*(Instruções de instalação de dependências, configuração do banco de dados e execução do sistema serão adicionadas a partir da consolidação da arquitetura da aplicação)*

---
*Projeto em fase de Levantamento de Requisitos e Modelagem Conceitual.*