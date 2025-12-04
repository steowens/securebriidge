# SecureBridge Integration Examples

## Table of Contents
- [Ollama Integration](#ollama-integration)
- [Vector Database + RAG](#vector-database--rag)
- [Web Application Integration](#web-application-integration)
- [Desktop Application](#desktop-application)

---

## Ollama Integration

### Basic Setup

The simplest integration - expose your local Ollama instance through SecureBridge.

**Client Configuration (`/etc/securebridge/client.yaml`):**
```yaml
client:
  server_url: "wss://bridge.yourdomain.com/appliance/connect"
  api_key: "your-appliance-key"
  appliance_id: "ollama-gpu-1"
  name: "Ollama on RTX 4090"

local_api:
  url: "http://localhost:11434"
  type: "openai"
  timeout: 120s

connection:
  reconnect: true
  reconnect_interval: 5s
  heartbeat_interval: 30s

logging:
  level: "info"

metrics:
  enabled: true
  port: 9091
```

**Test from anywhere:**
```bash
curl -X POST https://bridge.yourdomain.com/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "mixtral:8x7b",
    "messages": [
      {"role": "user", "content": "Explain quantum computing"}
    ]
  }'
```

### Available Ollama Models

List models through SecureBridge:
```bash
# This would need to be implemented as an admin endpoint
# For now, check directly on the client machine:
ssh client-machine
ollama list
```

### Multiple Models

Ollama can serve multiple models. Just reference them by name:

```bash
# Use Mixtral
curl -X POST https://bridge.yourdomain.com/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"model": "mixtral:8x7b", "messages": [...]}'

# Use Llama
curl -X POST https://bridge.yourdomain.com/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"model": "llama2:13b", "messages": [...]}'

# Use Qwen
curl -X POST https://bridge.yourdomain.com/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"model": "qwen2.5:7b", "messages": [...]}'
```

---

## Vector Database + RAG

### Architecture: Qdrant + Ollama + SecureBridge

```
┌─────────────┐
│   Web App   │
└──────┬──────┘
       │ HTTPS
       ▼
┌─────────────────┐
│  SecureBridge   │ (Cloud)
│     Server      │
└──────┬──────────┘
       │ WebSocket
       ▼
┌─────────────────┐
│  SecureBridge   │ (On-Premise)
│     Client      │
└──────┬──────────┘
       │ HTTP
       ▼
┌─────────────────┐     ┌──────────┐
│   RAG Service   │────▶│  Qdrant  │
│  (Python API)   │     └──────────┘
└──────┬──────────┘
       │
       ▼
┌─────────────────┐
│     Ollama      │
└─────────────────┘
```

### Option 1: RAG Service as OpenAI-Compatible Wrapper

Create a simple RAG service that wraps your vector DB + Ollama:

**rag_service.py:**
```python
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from qdrant_client import QdrantClient
from openai import OpenAI
import os

app = FastAPI()

# Initialize clients
qdrant = QdrantClient(host="localhost", port=6333)
ollama = OpenAI(base_url="http://localhost:11434/v1", api_key="ollama")

class ChatMessage(BaseModel):
    role: str
    content: str

class ChatRequest(BaseModel):
    model: str
    messages: list[ChatMessage]
    temperature: float = 0.7
    max_tokens: int = 2048

@app.post("/v1/chat/completions")
async def chat_completions(request: ChatRequest):
    # Get the user's last message
    user_message = request.messages[-1].content

    # Search vector DB for relevant context
    search_results = qdrant.search(
        collection_name="knowledge_base",
        query_vector=get_embedding(user_message),  # Your embedding function
        limit=5
    )

    # Build context from search results
    context = "\n".join([r.payload["text"] for r in search_results])

    # Add context to messages
    messages = [
        {"role": "system", "content": f"Use this context to answer:\n\n{context}"},
        *[{"role": m.role, "content": m.content} for m in request.messages]
    ]

    # Call Ollama
    response = ollama.chat.completions.create(
        model=request.model,
        messages=messages,
        temperature=request.temperature,
        max_tokens=request.max_tokens
    )

    return response

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
```

**SecureBridge Client Config:**
```yaml
local_api:
  url: "http://localhost:8000"  # Point to your RAG service
  type: "openai"
  timeout: 120s
```

**Start everything:**
```bash
# Terminal 1: Qdrant
docker run -p 6333:6333 qdrant/qdrant

# Terminal 2: Ollama
ollama serve

# Terminal 3: RAG Service
python rag_service.py

# Terminal 4: SecureBridge Client
securebridge-client -config /etc/securebridge/client.yaml
```

### Option 2: Direct Integration in Your Application

Use SecureBridge as your LLM provider, handle RAG in your application:

**Python Example:**
```python
from qdrant_client import QdrantClient
from openai import OpenAI

# Initialize clients
qdrant = QdrantClient(host="localhost", port=6333)
llm = OpenAI(
    base_url="https://bridge.yourdomain.com/v1",
    api_key="your-api-key"
)

def rag_query(user_question: str):
    # 1. Get embedding for the question
    embedding = get_embedding(user_question)  # Your embedding function

    # 2. Search vector DB
    results = qdrant.search(
        collection_name="documents",
        query_vector=embedding,
        limit=5
    )

    # 3. Build context
    context = "\n\n".join([
        f"Document {i+1}:\n{r.payload['text']}"
        for i, r in enumerate(results)
    ])

    # 4. Query LLM through SecureBridge
    response = llm.chat.completions.create(
        model="mixtral:8x7b",
        messages=[
            {
                "role": "system",
                "content": f"Answer based on these documents:\n\n{context}"
            },
            {
                "role": "user",
                "content": user_question
            }
        ]
    )

    return response.choices[0].message.content

# Use it
answer = rag_query("What is quantum entanglement?")
print(answer)
```

### LangChain Integration

```python
from langchain.chat_models import ChatOpenAI
from langchain.embeddings import HuggingFaceEmbeddings
from langchain.vectorstores import Qdrant
from langchain.chains import RetrievalQA
from qdrant_client import QdrantClient

# Initialize SecureBridge LLM
llm = ChatOpenAI(
    base_url="https://bridge.yourdomain.com/v1",
    api_key="your-api-key",
    model="mixtral:8x7b",
    temperature=0.7
)

# Initialize vector store
embeddings = HuggingFaceEmbeddings()
qdrant_client = QdrantClient(host="localhost", port=6333)
vectorstore = Qdrant(
    client=qdrant_client,
    collection_name="knowledge_base",
    embeddings=embeddings
)

# Create RAG chain
qa_chain = RetrievalQA.from_chain_type(
    llm=llm,
    chain_type="stuff",
    retriever=vectorstore.as_retriever(search_kwargs={"k": 5}),
    return_source_documents=True
)

# Query
result = qa_chain({"query": "Explain the main findings"})
print(result["result"])
print("\nSources:")
for doc in result["source_documents"]:
    print(f"- {doc.metadata}")
```

---

## Web Application Integration

### React Chat Application

**frontend/src/services/ai.ts:**
```typescript
const API_URL = 'https://bridge.yourdomain.com/v1';
const API_KEY = process.env.REACT_APP_SECUREBRIDGE_KEY!;

export interface Message {
  role: 'user' | 'assistant' | 'system';
  content: string;
}

export interface ChatRequest {
  model: string;
  messages: Message[];
  temperature?: number;
  max_tokens?: number;
}

export async function sendMessage(
  messages: Message[],
  model: string = 'mixtral:8x7b'
): Promise<string> {
  const response = await fetch(`${API_URL}/chat/completions`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${API_KEY}`
    },
    body: JSON.stringify({
      model,
      messages,
      temperature: 0.7,
      max_tokens: 2048
    })
  });

  if (!response.ok) {
    throw new Error(`API error: ${response.statusText}`);
  }

  const data = await response.json();
  return data.choices[0].message.content;
}
```

**frontend/src/components/Chat.tsx:**
```typescript
import React, { useState } from 'react';
import { sendMessage, Message } from '../services/ai';

export const Chat: React.FC = () => {
  const [messages, setMessages] = useState<Message[]>([]);
  const [input, setInput] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSend = async () => {
    if (!input.trim()) return;

    const userMessage: Message = { role: 'user', content: input };
    const newMessages = [...messages, userMessage];
    setMessages(newMessages);
    setInput('');
    setLoading(true);

    try {
      const response = await sendMessage(newMessages);
      setMessages([
        ...newMessages,
        { role: 'assistant', content: response }
      ]);
    } catch (error) {
      console.error('Error:', error);
      alert('Failed to send message');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="chat-container">
      <div className="messages">
        {messages.map((msg, i) => (
          <div key={i} className={`message ${msg.role}`}>
            <strong>{msg.role}:</strong> {msg.content}
          </div>
        ))}
      </div>
      <div className="input-area">
        <input
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyPress={(e) => e.key === 'Enter' && handleSend()}
          disabled={loading}
          placeholder="Type a message..."
        />
        <button onClick={handleSend} disabled={loading}>
          {loading ? 'Sending...' : 'Send'}
        </button>
      </div>
    </div>
  );
};
```

### Express.js Backend Proxy

For security, you might want to proxy requests through your backend:

**backend/src/routes/ai.ts:**
```typescript
import express from 'express';
import OpenAI from 'openai';

const router = express.Router();

const client = new OpenAI({
  baseURL: 'https://bridge.yourdomain.com/v1',
  apiKey: process.env.SECUREBRIDGE_API_KEY!
});

router.post('/chat', async (req, res) => {
  try {
    const { messages, model = 'mixtral:8x7b' } = req.body;

    const completion = await client.chat.completions.create({
      model,
      messages,
      temperature: 0.7,
      max_tokens: 2048
    });

    res.json({
      message: completion.choices[0].message.content,
      usage: completion.usage
    });
  } catch (error) {
    console.error('AI API error:', error);
    res.status(500).json({ error: 'Failed to process request' });
  }
});

export default router;
```

---

## Desktop Application

### Electron App Example

**main.js:**
```javascript
const { app, BrowserWindow, ipcMain } = require('electron');
const OpenAI = require('openai');

const client = new OpenAI({
  baseURL: 'https://bridge.yourdomain.com/v1',
  apiKey: process.env.SECUREBRIDGE_API_KEY
});

ipcMain.handle('send-message', async (event, messages) => {
  try {
    const completion = await client.chat.completions.create({
      model: 'mixtral:8x7b',
      messages: messages,
      temperature: 0.7
    });

    return completion.choices[0].message.content;
  } catch (error) {
    console.error('Error:', error);
    throw error;
  }
});

app.whenReady().then(() => {
  const win = new BrowserWindow({
    width: 800,
    height: 600,
    webPreferences: {
      nodeIntegration: false,
      contextIsolation: true,
      preload: path.join(__dirname, 'preload.js')
    }
  });

  win.loadFile('index.html');
});
```

**preload.js:**
```javascript
const { contextBridge, ipcRenderer } = require('electron');

contextBridge.exposeInMainWorld('ai', {
  sendMessage: (messages) => ipcRenderer.invoke('send-message', messages)
});
```

**renderer.js:**
```javascript
const messages = [];

async function sendMessage() {
  const input = document.getElementById('input').value;
  if (!input) return;

  messages.push({ role: 'user', content: input });
  displayMessage('user', input);

  try {
    const response = await window.ai.sendMessage(messages);
    messages.push({ role: 'assistant', content: response });
    displayMessage('assistant', response);
  } catch (error) {
    console.error('Error:', error);
    alert('Failed to send message');
  }
}

function displayMessage(role, content) {
  const messagesDiv = document.getElementById('messages');
  const messageDiv = document.createElement('div');
  messageDiv.className = `message ${role}`;
  messageDiv.textContent = `${role}: ${content}`;
  messagesDiv.appendChild(messageDiv);
}
```

---

## CLI Tool Example

**cli-chat.sh:**
```bash
#!/bin/bash

API_URL="https://bridge.yourdomain.com/v1/chat/completions"
API_KEY="your-api-key"
MODEL="mixtral:8x7b"

HISTORY_FILE="/tmp/chat_history.json"
echo "[]" > $HISTORY_FILE

function send_message() {
    local message="$1"

    # Add message to history
    local history=$(cat $HISTORY_FILE)
    history=$(echo "$history" | jq ". += [{\"role\": \"user\", \"content\": \"$message\"}]")

    # Send request
    local response=$(curl -s -X POST "$API_URL" \
        -H "Authorization: Bearer $API_KEY" \
        -H "Content-Type: application/json" \
        -d "{
            \"model\": \"$MODEL\",
            \"messages\": $history
        }")

    # Extract assistant response
    local assistant_message=$(echo "$response" | jq -r '.choices[0].message.content')

    # Add to history
    history=$(echo "$history" | jq ". += [{\"role\": \"assistant\", \"content\": \"$assistant_message\"}]")
    echo "$history" > $HISTORY_FILE

    echo "$assistant_message"
}

echo "Chat started. Type 'exit' to quit."
while true; do
    echo -n "You: "
    read user_input

    if [ "$user_input" = "exit" ]; then
        break
    fi

    echo -n "AI: "
    send_message "$user_input"
    echo
done
```

Usage:
```bash
chmod +x cli-chat.sh
./cli-chat.sh
```

---

## Best Practices

1. **API Key Security**: Never expose API keys in frontend code. Use environment variables or backend proxies.

2. **Error Handling**: Always handle network errors and API failures gracefully.

3. **Rate Limiting**: Implement client-side rate limiting to respect server limits.

4. **Streaming** (Future): When streaming is implemented, use it for better UX:
   ```javascript
   const stream = await client.chat.completions.create({
     model: 'mixtral:8x7b',
     messages: messages,
     stream: true
   });

   for await (const chunk of stream) {
     const content = chunk.choices[0]?.delta?.content || '';
     updateUI(content);
   }
   ```

5. **Context Management**: Keep conversation history manageable to avoid token limits.

6. **Model Selection**: Allow users to choose models based on their needs (speed vs quality).
