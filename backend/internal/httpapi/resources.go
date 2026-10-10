package httpapi

type field struct {
	name     string
	kind     string
	max      int
	optional bool
}

type contact struct{ key, table, owner, column string }
type resource struct {
	table, key, label, joins, extra, search string
	fields                                  []field
	contacts                                []contact
	readOnly                                bool
}

func text(name string, max int) field          { return field{name: name, kind: "text", max: max} }
func identifier(name string, length int) field { return field{name: name, kind: "digits", max: length} }
func integer(name string) field                { return field{name: name, kind: "integer"} }
func date(name string) field                   { return field{name: name, kind: "date"} }
func optional(name string, max int) field {
	return field{name: name, kind: "text", max: max, optional: true}
}
func address() []field {
	return []field{text("rua", 150), text("numero", 20), text("bairro", 100), text("cidade", 100), field{name: "estado", kind: "state", max: 2}, identifier("cep", 8)}
}
func withAddress(fields []field) []field { return append(fields, address()...) }

var resources = map[string]resource{
	"ubs":          {table: "UBS", key: "codigo", label: "nome", search: "t.codigo, t.nome, t.bairro, t.cidade", fields: withAddress([]field{integer("codigo"), text("nome", 150), text("horario_func", 100)}), contacts: []contact{{"telefones", "UBS_TELEFONE", "ubs_codigo", "telefone"}}},
	"funcionarios": {table: "FUNCIONARIO", key: "cpf", label: "nome", joins: " LEFT JOIN UBS u ON u.codigo=t.ubs_codigo", extra: ", u.nome AS ubs_nome", search: "t.cpf,t.nome,t.cargo,t.login,u.nome", fields: []field{identifier("cpf", 11), text("nome", 150), text("cargo", 100), text("login", 100), field{name: "senha", kind: "password", max: 72}, integer("ubs_codigo"), date("data_contratacao")}, contacts: []contact{{"telefones", "FUNCIONARIO_TELEFONE", "funcionario_cpf", "telefone"}, {"emails", "FUNCIONARIO_EMAIL", "funcionario_cpf", "email"}}},
	"suprimentos":  {table: "SUPRIMENTO", key: "codigo", label: "nome", search: "t.codigo,t.nome,t.tipo,t.principio_ativo,t.formato", fields: []field{integer("codigo"), text("nome", 150), field{name: "tipo", kind: "supplyType", max: 50}, optional("principio_ativo", 150), optional("dosagem", 100), text("formato", 100)}},
	"fornecedores": {table: "FORNECEDOR", key: "cnpj", label: "razao_social", search: "t.cnpj,t.razao_social", fields: []field{identifier("cnpj", 14), text("razao_social", 150)}, contacts: []contact{{"telefones", "FORNECEDOR_TELEFONE", "fornecedor_cnpj", "telefone"}, {"emails", "FORNECEDOR_EMAIL", "fornecedor_cnpj", "email"}}},
	"lotes":        {table: "LOTE", key: "numero_lote", label: "numero_lote", joins: " LEFT JOIN UBS u ON u.codigo=t.ubs_codigo LEFT JOIN SUPRIMENTO s ON s.codigo=t.suprimento_codigo LEFT JOIN FORNECEDOR f ON f.cnpj=t.fornecedor_cnpj", extra: ", u.nome AS ubs_nome, s.nome AS suprimento_nome, f.razao_social AS fornecedor_nome, DATEDIFF(t.data_validade,CURRENT_DATE) AS dias_vencimento", search: "t.numero_lote,u.nome,s.nome,f.razao_social", fields: []field{text("numero_lote", 50), field{name: "quantidade", kind: "quantity"}, date("data_fabricacao"), date("data_validade"), integer("ubs_codigo"), integer("suprimento_codigo"), identifier("fornecedor_cnpj", 14)}},
	"medicos":      {table: "MEDICO", key: "crm", label: "nome", search: "t.crm,t.nome", fields: []field{text("crm", 20), text("nome", 150)}, contacts: []contact{{"telefones", "MEDICO_TELEFONE", "medico_crm", "telefone"}, {"emails", "MEDICO_EMAIL", "medico_crm", "email"}, {"especialidades", "MEDICO_ESPECIALIDADE", "medico_crm", "especialidade"}}},
	"pacientes":    {table: "PACIENTE", key: "cns", label: "nome", search: "t.cns,t.cpf,t.nome,t.cidade", extra: ", TIMESTAMPDIFF(YEAR,t.data_nascimento,CURRENT_DATE) AS idade", fields: withAddress([]field{identifier("cns", 15), identifier("cpf", 11), text("nome", 150), date("data_nascimento")}), contacts: []contact{{"telefones", "PACIENTE_TELEFONE", "paciente_cns", "telefone"}, {"emails", "PACIENTE_EMAIL", "paciente_cns", "email"}}},
	"dispensacoes": {table: "DISPENSACAO", key: "protocolo", label: "protocolo", readOnly: true, joins: " LEFT JOIN FUNCIONARIO f ON f.cpf=t.funcionario_cpf LEFT JOIN PACIENTE p ON p.cns=t.paciente_cns LEFT JOIN MEDICO m ON m.crm=t.medico_crm LEFT JOIN UBS u ON u.codigo=f.ubs_codigo", extra: ", f.nome AS funcionario_nome, p.nome AS paciente_nome, m.nome AS medico_nome, u.nome AS ubs_nome", search: "t.protocolo,f.nome,p.nome,m.nome,u.nome", fields: []field{text("protocolo", 50), field{name: "data_hora", kind: "datetime"}, optional("observacoes", 65535), identifier("funcionario_cpf", 11), identifier("paciente_cns", 15), text("medico_crm", 20), date("data_emissao_receita")}},
}
