/**
 * SSE消息类型
 */
export interface SSEMessage {
  type: 'content' | 'title' | 'done' | 'error'
  content?: string
  title?: string
  error?: string
}

/**
 * SSE流式响应处理器
 */
export class StreamResponseHandler {
  private reader: ReadableStreamDefaultReader<Uint8Array>
  private decoder: TextDecoder
  private buffer: string
  private currentEvent: string
  private currentData: string
  private isDoneCalled: boolean // 添加标志确保onDone只被调用一次

  constructor(response: Response) {
    if (!response.body) {
      throw new Error('响应体为空')
    }
    
    this.reader = response.body.getReader()
    this.decoder = new TextDecoder()
    this.buffer = ''
    this.currentEvent = ''
    this.currentData = ''
    this.isDoneCalled = false // 初始化标志
  }

  /**
   * 处理流式响应
   */
  async process(
    onMessage: (data: string) => void,
    onTitle: (title: string) => void,
    onDone: () => void,
    onError: (error: string) => void
  ): Promise<void> {
    // 创建安全的onDone函数，确保只调用一次
    const safeOnDone = () => {
      if (!this.isDoneCalled) {
        this.isDoneCalled = true
        onDone()
      }
    }

    try {
      while (true) {
        const { done, value } = await this.reader.read()
        if (done) {
          // 流结束时不再调用 onDone，由后端发送 done 事件
          break
        }

        this.buffer += this.decoder.decode(value, { stream: true })
        const lines = this.buffer.split('\n')
        this.buffer = lines.pop() || ''

        for (const line of lines) {
          if (line.trim() === '') {
            await this.processEvent(onMessage, onTitle, safeOnDone, onError)
            continue
          }

          if (line.startsWith('event:')) {
            this.currentEvent = line.substring(6).trim()
          } else if (line.startsWith('data:')) {
            this.currentData = line.substring(5).trim()
          }
        }
      }
    } catch (error) {
      onError(`读取流失败: ${error}`)
    } finally {
      this.reader.releaseLock()
    }
  }

  /**
   * 处理单个事件
   */
  private async processEvent(
    onMessage: (data: string) => void,
    onTitle: (title: string) => void,
    onDone: () => void,
    onError: (error: string) => void
  ): Promise<void> {
    if (!this.currentEvent || !this.currentData) {
      return
    }

    try {
      if (this.currentEvent === 'message') {
        await this.processMessageEvent(onMessage, onTitle, onDone, onError)
      }
    } catch (e) {
      onError(`处理事件失败: ${e}`)
    } finally {
      this.currentEvent = ''
      this.currentData = ''
    }
  }

  /**
   * 处理消息事件
   */
  private async processMessageEvent(
    onMessage: (data: string) => void,
    onTitle: (title: string) => void,
    onDone: () => void,
    onError: (error: string) => void
  ): Promise<void> {
    try {
      // 解析JSON格式的数据
      const jsonData = JSON.parse(this.currentData)
      
      if (jsonData.type === 'content') {
        onMessage(jsonData.content)
      } else if (jsonData.type === 'title') {
        onTitle(jsonData.title)
      } else if (jsonData.type === 'done') {
        onDone()
      } else if (jsonData.type === 'error' && jsonData.error) {
        onError(jsonData.error)
      } else {
        if (this.currentData.trim()) {
          onMessage(this.currentData)
        }
      }
    } catch (jsonError) {
      if (this.currentData.trim()) {
        onMessage(this.currentData)
      }
    }
  }
}

/**
 * SSE流式响应处理函数
 */
export const handleStreamResponse = async (
  response: Response,
  onMessage: (data: string) => void,
  onTitle: (title: string) => void,
  onDone: () => void,
  onError: (error: string) => void
): Promise<void> => {
  const handler = new StreamResponseHandler(response)
  await handler.process(onMessage, onTitle, onDone, onError)
}