import { shortKeyNames, winPositionKeys, winShortKeyNames } from './constants'

const fnPrefixes = ['fn_shift_', 'fn_']
const prefixes = ['numpad', 'num_', 'num']

export function getShortName (key: string, mode = 'mac'): string {
  let keyName = key
  // a layer prefix can precede a number one: fn_num1 -> num1 -> 1
  for (const prefix of fnPrefixes) {
    if (keyName.startsWith(prefix)) {
      keyName = keyName.slice(prefix.length)
      break
    }
  }
  for (const prefix of prefixes) {
    if (keyName.startsWith(prefix)) {
      keyName = keyName.slice(prefix.length)
      break
    }
  }
  if (mode === 'win' && winShortKeyNames[keyName]) {
    return winShortKeyNames[keyName]
  }
  if (shortKeyNames[keyName]) {
    return shortKeyNames[keyName]
  }
  if (keyName.length <= 3) {
    return keyName.toUpperCase()
  }
  return ''
}

// getPositionName returns the label of a physical key position
export function getPositionName (code: string, mode = 'mac'): string {
  const key = mode === 'win' ? winPositionKeys[code] ?? code : code
  return getShortName(key, mode)
}
