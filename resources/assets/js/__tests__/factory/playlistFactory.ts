import factory from 'factoria'
import { faker } from '@faker-js/faker'

export default (): Playlist => ({
  type: 'playlists',
  owner_id: faker.string.ulid(),
  id: faker.string.uuid(),
  description: faker.lorem.sentence(),
  folder_id: faker.string.uuid(),
  name: faker.word.words(2),
  is_smart: false,
  rules: [],
  limit: null,
  order: null,
  is_collaborative: false,
  cover: faker.image.url(),
  permissions: {
    edit: faker.datatype.boolean(),
    delete: faker.datatype.boolean(),
  },
})

export const states: Record<string, () => Omit<Partial<Playlist>, 'type'>> = {
  smart: () => ({
    is_smart: true,
    rules: [factory('smart-playlist-rule-group').make() as SmartPlaylistRuleGroup],
  }),
  orphan: () => ({
    folder_id: null,
  }),
}
