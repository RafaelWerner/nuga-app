import { describe, expect, it } from 'vitest'

import { getPositionName, getShortName } from '../key-name'

describe('getShortName', () => {
  it('should return the short name if it exists', () => {
    expect(getShortName('lmeta')).toEqual('⌘')
  })

  it('should return Windows labels in win mode', () => {
    expect(getShortName('lmeta', 'win')).toEqual('Win')
    expect(getShortName('ralt', 'win')).toEqual('Alt')
    expect(getShortName('lshift', 'win')).toEqual('⇧')
  })

  it('should return the key without prefix if it matches any prefix', () => {
    expect(getShortName('numpad2')).toEqual('2')
    expect(getShortName('num1')).toEqual('1')
    expect(getShortName('fn_num1')).toEqual('1')
    expect(getShortName('fn_shift_minus')).toEqual('-')
    expect(getShortName('fn_esc')).toEqual('Esc')
  })

  it('should return the key in uppercase if it has length <= 3', () => {
    expect(getShortName('abc')).toEqual('ABC')
    expect(getShortName('123')).toEqual('123')
  })

  it('should return an empty string if no conditions are met', () => {
    expect(getShortName('longKey')).toEqual('')
  })
})

describe('getPositionName', () => {
  it('should swap Alt and Win positions in win mode', () => {
    expect(getPositionName('lalt', 'win')).toEqual('Win')
    expect(getPositionName('lmeta', 'win')).toEqual('Alt')
    expect(getPositionName('rmeta', 'win')).toEqual('Alt')
    expect(getPositionName('lalt', 'mac')).toEqual('⌥')
  })
})
