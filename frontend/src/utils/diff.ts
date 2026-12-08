export function changedKeys(
  before: Record<string, unknown> | null | undefined,
  after: Record<string, unknown> | null | undefined
): string[] {
  const keys = new Set([...Object.keys(before || {}), ...Object.keys(after || {})])
  return [...keys].filter((key) => JSON.stringify(before?.[key]) !== JSON.stringify(after?.[key]))
}

export function jsonLines(value: unknown): string[] {
  if (value === null || value === undefined) return ['—']
  try {
    return JSON.stringify(value, null, 2).split('\n')
  } catch {
    return [String(value)]
  }
}

export function lineMatchesKey(line: string, keys: string[]): boolean {
  return keys.some((key) => line.includes(`"${key}":`))
}

/** 审计变更字段中文名；未登记字段统一显示「其他字段」，不直出英文键名。 */
export const auditFieldLabels: Record<string, string> = {
  code: '设备编号',
  name: '名称',
  type: '类型',
  status: '状态',
  orgId: '所属组织',
  orgName: '组织名称',
  healthStatus: '健康状态',
  healthScore: '健康分',
  model: '型号',
  manufacturer: '制造商',
  ratedPowerKw: '额定功率',
  ratedSpeedRpm: '额定转速',
  installPosition: '安装位置',
  paramCode: '参数编码',
  paramCodes: '参数列表',
  paramName: '参数名称',
  unit: '单位',
  valueType: '值类型',
  rangeMin: '量程下限',
  rangeMax: '量程上限',
  sensorSn: '传感器编号',
  pointCode: '测点编码',
  equipmentId: '所属设备',
  level: '等级',
  direction: '方向',
  op: '比较符',
  value: '阈值',
  valueHigh: '高侧阈值',
  durationPoints: '持续点数',
  deletedAt: '删除时间',
  version: '数据版本'
}

export function auditFieldLabel(key: string): string {
  return auditFieldLabels[key] || '其他字段'
}
