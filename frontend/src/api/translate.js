import request from '@/utils/request'

/**
 * 翻译文本
 */
export function translate(data) {
  return request({
    url: '/translate',
    method: 'post',
    data,
  })
}

/**
 * 批量翻译
 */
export function batchTranslate(data) {
  return request({
    url: '/translate/batch',
    method: 'post',
    data,
  })
}

/**
 * 获取翻译历史
 */
export function getHistory(params) {
  return request({
    url: '/translate/history',
    method: 'get',
    params,
  })
}

/**
 * 删除翻译历史
 */
export function deleteHistory(id) {
  return request({
    url: `/translate/history/${id}`,
    method: 'delete',
  })
}
