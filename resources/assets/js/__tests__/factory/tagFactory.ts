import { faker } from '@faker-js/faker'

export default (): Tag => ({
  type: 'tags',
  id: faker.string.ulid().toLowerCase(),
  name: faker.word.sample(),
  item_count: faker.number.int({ min: 1, max: 100 }),
})
