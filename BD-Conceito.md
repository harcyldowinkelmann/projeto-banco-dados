# Modelo Conceitual de Dados - TechSaúde Dourados

Este documento apresenta o Diagrama Entidade-Relacionamento (DER) para o sistema de gerenciamento de suprimentos e dispensação da rede municipal de saúde. A modelagem isola as entidades transacionais e de catálogo para garantir integridade e evitar anomalias.

## Diagrama Entidade-Relacionamento (DER)

```mermaid
erDiagram
    UBS ||--o{ FUNCIONARIO : emprega
    UBS ||--o{ LOTE : armazena
    FORNECEDOR ||--o{ LOTE : fornece
    SUPRIMENTO ||--o{ LOTE : possui
    PACIENTE ||--o{ DISPENSACAO : recebe
    MEDICO ||--o{ DISPENSACAO : prescreve
    FUNCIONARIO ||--o{ DISPENSACAO : registra
    DISPENSACAO ||--|{ ITEM_DISPENSACAO : contem
    LOTE ||--o{ ITEM_DISPENSACAO : abatido_em

    UBS {
        int id_ubs PK
        string nome
        string endereco
        string bairro
        string telefone
        string horario_func
    }
    FUNCIONARIO {
        int id_funcionario PK
        int id_ubs FK
        string nome
        string cpf
        string cargo
        string login
        string hash_senha
        date data_contratacao
    }
    SUPRIMENTO {
        int id_suprimento PK
        string nome_referencia
        string principio_ativo
        string dosagem
        string formato
        string tipo "Ex: Medicamento, Insumo"
        string categoria
    }
    LOTE {
        int id_lote PK
        int id_suprimento FK
        int id_fornecedor FK
        int id_ubs FK
        int quantidade
        date data_fabricacao
        date data_validade "Regra de negócio: Mantida no lote"
    }
    FORNECEDOR {
        int id_fornecedor PK
        string razao_social
        string cnpj
        string telefone
        string email
    }
    MEDICO {
        int id_medico PK
        string nome
        string crm
        string especialidade
    }
    PACIENTE {
        int id_paciente PK
        string nome
        string cpf
        string cns
        date data_nascimento
        string endereco
    }
    DISPENSACAO {
        int id_dispensacao PK
        int id_paciente FK
        int id_medico FK
        int id_funcionario FK
        datetime data_hora
        string observacoes
    }
    ITEM_DISPENSACAO {
        int id_item PK
        int id_dispensacao FK
        int id_lote FK
        int quantidade_entregue
    }
```

## Justificativas da Arquitetura

- **Separação Transacional:** A quebra entre `DISPENSACAO` e `ITEM_DISPENSACAO` resolve o problema de múltiplas retiradas em um único atendimento, impedindo a duplicação de dados referentes aos pacientes e médicos em uma mesma visita à UBS.
- **Validade e Integridade:** A data de validade é mantida estritamente na entidade `LOTE`. Isso garante o cumprimento das normas de normalização, visto que um `SUPRIMENTO` atua apenas como catálogo conceitual e não possui vencimento inerente, sendo a matéria física (lote) a portadora real dessa propriedade.
