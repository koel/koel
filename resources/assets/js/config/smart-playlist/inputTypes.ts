import {
  beginsWith,
  contains,
  endsWith,
  inLast,
  is,
  isBetween,
  isGreaterThan,
  isIn,
  isLessThan,
  isNot,
  isNotIn,
  notContain,
  notInLast,
} from '@/config/smart-playlist/operators'

const inputTypes: SmartPlaylistInputTypes = {
  text: [is, isNot, contains, notContain, beginsWith, endsWith],
  number: [is, isNot, isGreaterThan, isLessThan, isBetween],
  date: [is, isNot, inLast, notInLast, isBetween],
  rating: [is, isNot, isGreaterThan, isLessThan, isBetween],
  boolean: [is, isNot],
  playlist: [isIn, isNotIn],
  tag: [is, isNot],
}

export default inputTypes
