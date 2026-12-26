import { faker } from '@faker-js/faker'
import liveEventFactory from '@/__tests__/factory/liveEventFactory'

export default (): ArtistLiveEvent => {
  return {
    ...liveEventFactory(),
    dates: {
      start: 'Sat, 9 Jan 2027, 20:00',
      end: null,
    },
    artist: {
      id: faker.string.ulid(),
      name: faker.person.fullName(),
    },
  }
}
