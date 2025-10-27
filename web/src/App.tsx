import { useState, useEffect, useCallback, useRef } from 'react'
import { ConversationService, QAService, MessageService } from './services'
import { APP_CONSTANTS } from './constants'
import { Sidebar } from './components/common/Sidebar'
import { ChatContainer } from './components/chat/ChatContainer'
import { Conversation, Message } from './types'
import './App.css'

function App() {
  // 状态管理
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [messages, setMessages] = useState<Message[]>([])
  const [inputValue, setInputValue] = useState('')
  const [isLoading, setIsLoading] = useState(false)
  const [isStreaming, setIsStreaming] = useState(false)
  const [streamMode, setStreamMode] = useState(true)
  const [currentConversationId, setCurrentConversationId] = useState<string | null>(null)
  const [isDeletingConversation, setIsDeletingConversation] = useState(false)
  const [isLoadingConversations, setIsLoadingConversations] = useState(false)
  const [isCreatingConversation, setIsCreatingConversation] = useState(false)
  const [isLoadingMessages, setIsLoadingMessages] = useState(false)
  const [messageCache, setMessageCache] = useState<Record<string, Message[]>>({})

  // 使用useRef存储服务实例，避免重复创建
  const conversationServiceRef = useRef(new ConversationService(APP_CONSTANTS.DEFAULT_USER_ID))
  const messagesEndRef = useRef<HTMLDivElement>(null)
  const currentMessageId = useRef<string | null>(null)
  const shouldScrollToBottom = useRef(false)
  const isInitialized = useRef(false)

  // 滚动到底部
  const scrollToBottom = useCallback(() => {
    if (!messagesEndRef.current) return;
    
    console.log('执行滚动到底部');
    messagesEndRef.current.scrollIntoView({ behavior: 'smooth', block: 'end' });
    
    // 备用方法：直接设置scrollTop
    setTimeout(() => {
      const container = messagesEndRef.current?.parentElement;
      if (container) {
        container.scrollTop = container.scrollHeight;
        console.log('使用备用滚动方法');
      }
    }, 50);
  }, []);

  // 加载会话列表
  const loadConversations = useCallback(async () => {
    try {
      setIsLoadingConversations(true)
      const data = await conversationServiceRef.current.getConversations()
      setConversations(data)
    } catch (error) {
      console.error('加载会话列表失败:', error)
    } finally {
      setIsLoadingConversations(false)
    }
  }, [])

  // 加载指定会话的消息
  const loadConversationMessages = useCallback(async (conversationId: string) => {
    try {
      setIsLoadingMessages(true);
      const data = await conversationServiceRef.current.getConversationMessages(conversationId);
      setMessages(data);
      setMessageCache(prev => ({ ...prev, [conversationId]: data }));
      shouldScrollToBottom.current = true;
    } catch (error) {
      console.error('加载会话消息失败:', error);
    } finally {
      setIsLoadingMessages(false);
    }
  }, []);

  // 创建新会话
  const createConversation = useCallback(async (title?: string) => {
    try {
      setIsCreatingConversation(true);
      const newConversation = await conversationServiceRef.current.createConversation(title || '新会话');
      setConversations(prev => [newConversation, ...prev]);
      setCurrentConversationId(newConversation.id);
      setMessages([]);
      shouldScrollToBottom.current = true;
      return newConversation;
    } catch (error) {
      console.error('创建会话失败:', error);
      throw error;
    } finally {
      setIsCreatingConversation(false);
    }
  }, []);

  // 删除会话
  const deleteConversation = useCallback(async (conversationId: string) => {
    if (!confirm('确定要删除这个会话吗？')) return;
    
    setIsDeletingConversation(true);
    try {
      await conversationServiceRef.current.deleteConversation(conversationId);
      setConversations(prev => prev.filter(conv => conv.id !== conversationId));
      
      // 从缓存中删除对应会话的消息
      setMessageCache(prev => {
        const newCache = { ...prev };
        delete newCache[conversationId];
        return newCache;
      });
      
      if (currentConversationId === conversationId) {
        setCurrentConversationId(null);
        setMessages([]);
        shouldScrollToBottom.current = true;
      }
    } catch (error) {
      console.error('删除会话失败:', error);
    } finally {
      setIsDeletingConversation(false);
    }
  }, [currentConversationId]);

  // 创建新会话
  const handleNewConversation = useCallback(async () => {
    setMessageCache({});
    await createConversation('新会话');
    shouldScrollToBottom.current = true;
  }, [createConversation]);

  // 流式模式切换处理
  useEffect(() => {
    // 这里可以添加流式模式切换时的逻辑
    console.log('流式模式已切换:', streamMode)
  }, [streamMode])

  // 切换流式模式
  const handleToggleStreamMode = useCallback(() => {
    setStreamMode(prev => !prev)
  }, [])

  // 处理普通响应
  const handleNormalResponse = useCallback(async (question: string) => {
    // 确保有当前会话
    let conversationId = currentConversationId;
    if (!conversationId) {
      const newConversation = await createConversation();
      conversationId = newConversation.id;
    }
    
    try {
      // 添加用户消息
      const userMessage = MessageService.createUserMessage(question);
      setMessages(prev => {
        const updatedMessages = [...prev, userMessage];
        if (conversationId) {
          setMessageCache(prevCache => ({
            ...prevCache,
            [conversationId]: updatedMessages
          }));
        }
        shouldScrollToBottom.current = true;
        return updatedMessages;
      });
      
      // 调用问答服务
      const qaService = new QAService(APP_CONSTANTS.DEFAULT_USER_ID, conversationId!);
      const result = await qaService.askQuestion(question);
      
      // 添加AI回复
      const aiMessage = MessageService.createAssistantMessage(result.answer);
      setMessages(prev => {
        const updatedMessages = [...prev, aiMessage];
        if (conversationId) {
          setMessageCache(prevCache => ({
            ...prevCache,
            [conversationId]: updatedMessages
          }));
        }
        shouldScrollToBottom.current = true;
        return updatedMessages;
      });
    } catch (error: any) {
      const errorMsg = MessageService.createErrorMessage(error instanceof Error ? error.message : '未知错误');
      setMessages(prev => {
        const updatedMessages = [...prev, errorMsg];
        
        if (conversationId) {
          setMessageCache(prevCache => ({
            ...prevCache,
            [conversationId]: updatedMessages
          }));
        }
        shouldScrollToBottom.current = true;
        return updatedMessages;
      });
    }
  }, [currentConversationId, createConversation]);

  // 处理流式响应
  const handleStreamResponse = useCallback(async (question: string, userMessage?: Message) => {
    setIsLoading(true);
    setIsStreaming(true);
    shouldScrollToBottom.current = true;
    
    try {
      // 确保有当前会话
      let conversationId = currentConversationId;
      if (!conversationId) {
        const newConversation = await createConversation();
        conversationId = newConversation.id;
      }
      
      // 如果用户消息已经存在，则直接使用，否则创建新的
      const finalUserMessage = userMessage || MessageService.createUserMessage(question);
      if (!userMessage) {
        setMessages(prev => [...prev, finalUserMessage]);
      }
      
      // 创建AI消息占位符
      const aiMessage = MessageService.createAssistantMessage('');
      setMessages(prev => [...prev, aiMessage]);
      currentMessageId.current = aiMessage.id.toString();
      
      // 流式处理
      const qaService = new QAService(APP_CONSTANTS.DEFAULT_USER_ID, conversationId!);
      
      await qaService.askQuestionStream(question,
        (content) => {
          // 处理流式内容
          setMessages(prev => 
            prev.map(msg => 
              msg.id === aiMessage.id 
                ? { ...msg, content: msg.content + content }
                : msg
            )
          );
          shouldScrollToBottom.current = true;
        },
        (title) => {
          // 更新会话标题
          setConversations(prev => 
            prev.map(conv => 
              conv.id === conversationId 
                ? { ...conv, title } 
                : conv
            )
          );
        },
        () => {
          // 流式处理完成 - 更新缓存
          setMessages(prev => {
            setMessageCache(prevCache => ({
              ...prevCache,
              [conversationId!]: prev
            }));
            return prev;
          });
          shouldScrollToBottom.current = true;
        },
        (error) => {
          console.error('流式处理失败:', error);
          setMessages(prev => prev.filter(msg => msg.id !== currentMessageId.current));
          shouldScrollToBottom.current = true;
        }
      );
      
    } catch (error) {
      console.error('流式处理失败:', error);
      setMessages(prev => prev.filter(msg => msg.id !== currentMessageId.current));
      shouldScrollToBottom.current = true;
      throw error;
    } finally {
      setIsLoading(false);
      setIsStreaming(false);
      currentMessageId.current = null;
      shouldScrollToBottom.current = false;
    }
  }, [currentConversationId, createConversation]);

  // 发送消息
  const handleSubmit = useCallback(async (e: React.FormEvent) => {
    e.preventDefault();
    if (!inputValue.trim() || isLoading || isStreaming) return;

    const question = inputValue.trim();
    setInputValue('');
    
    // 确保有会话
    let conversationId = currentConversationId;
    if (!conversationId) {
      const newConversation = await createConversation();
      conversationId = newConversation.id;
    }

    // 添加用户消息
    const userMessage = MessageService.createUserMessage(question);
    setMessages(prev => {
      const updatedMessages = [...prev, userMessage];
      // 更新缓存
      if (conversationId) {
        setMessageCache(prevCache => ({
          ...prevCache,
          [conversationId]: updatedMessages
        }));
      }
      return updatedMessages;
    });
    // 确保滚动到底部
    shouldScrollToBottom.current = true;
    
    setIsLoading(true);

    try {
      if (streamMode) {
        await handleStreamResponse(question, userMessage);
      } else {
        await handleNormalResponse(question);
      }
    } catch (error: any) {
      setMessages(prev => {
        const errorMsg = MessageService.createErrorMessage(error instanceof Error ? error.message : '未知错误');
        const updatedMessages = [...prev, errorMsg];
        
        // 更新缓存
        if (conversationId) {
          setMessageCache(prevCache => ({
            ...prevCache,
            [conversationId]: updatedMessages
          }));
        }
        return updatedMessages;
      });
      // 确保滚动到底部
      shouldScrollToBottom.current = true;
    } finally {
      setIsLoading(false);
    }
  }, [
    inputValue,
    isLoading,
    isStreaming,
    currentConversationId,
    streamMode,
    createConversation,
    handleStreamResponse,
    handleNormalResponse
  ])

  // 键盘快捷键处理
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'n') {
        e.preventDefault()
        handleNewConversation()
      }
    }

    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [handleNewConversation])

  // 初始化加载
  useEffect(() => {
    if (!isInitialized.current) {
      isInitialized.current = true
      loadConversations()
    }
  }, [loadConversations])

  // 会话切换时加载消息
  useEffect(() => {
    if (currentConversationId) {
      // 检查缓存中是否有数据
      const cachedMessages = messageCache[currentConversationId]
      if (cachedMessages) {
        // 使用缓存数据，无需加载状态
        setMessages(cachedMessages);
        shouldScrollToBottom.current = true;
      } else {
        // 缓存中没有数据，需要加载
        loadConversationMessages(currentConversationId);
      }
    } else if (!currentConversationId) {
      setMessages([]);
    }
  }, [currentConversationId, loadConversationMessages]); // 移除 messageCache 依赖，避免缓存更新时重新加载

  // 处理消息变化和滚动
  useEffect(() => {
    if (shouldScrollToBottom.current) {
      const timer = setTimeout(() => {
        scrollToBottom();
        shouldScrollToBottom.current = false;
      }, 50); // 减少延迟时间
      
      return () => clearTimeout(timer);
    }
  }, [messages, scrollToBottom]);

  return (
    <div className="flex flex-col h-screen bg-gray-50 app">
      <Sidebar
        conversations={conversations}
        currentConversationId={currentConversationId}
        onConversationClick={setCurrentConversationId}
        onNewConversation={handleNewConversation}
        onDeleteConversation={deleteConversation}
        onToggleStreamMode={handleToggleStreamMode}
        streamMode={streamMode}
        isLoadingConversations={isLoadingConversations}
        isCreatingConversation={isCreatingConversation}
        isDeletingConversation={isDeletingConversation}
        collapsed={false}
        isVisible={true}
        isMobile={false}
        onToggleSidebar={() => {}}
      />
      <div className="flex-1 flex flex-col overflow-hidden main-content">
        <ChatContainer
          messages={messages}
          isLoading={isLoading}
          isLoadingMessages={isLoadingMessages}
          isStreaming={isStreaming}
          currentConversationId={currentConversationId}
          inputValue={inputValue}
          onInputChange={setInputValue}
          onSubmit={handleSubmit}
          onCreateConversation={handleNewConversation}
          messagesEndRef={messagesEndRef}
        />
        <div ref={messagesEndRef} />
      </div>
    </div>
  );
}

export default App