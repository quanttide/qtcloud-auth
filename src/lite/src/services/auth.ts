// 身份云客户端：登录态与账号信息走 react-quanttide-auth（内部即 quanttide-auth 的 AuthClient），
// 这里只保留需要直接调客户端实例的写操作（改昵称、改密码）。
import { AuthClient } from 'quanttide-auth'

export const authClient = new AuthClient()
