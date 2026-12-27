const NAMES = [
  'Janeiro',
  'Fevereiro',
  'Março',
  'Abril',
  'Maio',
  'Junho',
  'Julho',
  'Agosto',
  'Setembro',
  'Outubro',
  'Novembro',
  'Dezembro',
];

// "2026-11" vira "Novembro de 2026"; valor inválido volta como veio
export function formatMonth(value: string): string {
  const [year, month] = value.split('-');
  const name = NAMES[Number(month) - 1];
  return year && name ? `${name} de ${year}` : value;
}
