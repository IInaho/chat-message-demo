import React, { useRef } from 'react';

interface ChatInputProps {
  inputValue: string;
  onInputChange: (value: string) => void;
  onSubmit: (e: React.FormEvent) => void;
  disabled: boolean;
  isLoading: boolean;
  placeholder: string;
  autoFocus?: boolean;
}

export const ChatInput: React.FC<ChatInputProps> = ({
  inputValue,
  onInputChange,
  onSubmit,
  disabled,
  isLoading,
  placeholder,
  autoFocus = true
}) => {
  const inputRef = useRef<HTMLInputElement>(null);

  return (
    <form onSubmit={onSubmit} className="input-form">
      <div className="input-container">
        <input
          ref={inputRef}
          type="text"
          value={inputValue}
          onChange={(e) => onInputChange(e.target.value)}
          placeholder={placeholder}
          disabled={disabled}
          className="message-input"
          autoFocus={autoFocus}
        />
        <button
          type="submit"
          disabled={disabled || !inputValue.trim()}
          className="send-button"
          title={isLoading ? '发送中...' : '发送消息'}
        >
          {isLoading ? (
            <div className="loading-animation">
              <span className="loading-dot"></span>
              <span className="loading-dot"></span>
              <span className="loading-dot"></span>
            </div>
          ) : (
            <span className="send-icon">➤</span>
          )}
        </button>
      </div>
    </form>
  );
};