import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import channelMonitorV2 from './channelMonitorV2'
import batchImage from './batchImage'
import admin from './admin'
import homeMessages from './home'

export default {
  adminAccessKeys,
  mcp,
  ...homeMessages,
  ...channelMonitorV2,
  ...batchImage,
  admin,
}
