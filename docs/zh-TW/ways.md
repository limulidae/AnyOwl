# 各種管道

ai-porter 只走正門：官方的程式、官方的 API，或在自己電腦上跑的模型。這張表從 adapter 直接產生，每一條規定都有人讀過原文，日期寫在後面。這不是法律意見；對外公開的網站請自己看原文，需要時問那家公司。

## 用已經付費的方案，透過官方的程式

| AI | 官方文件 | 規定怎麼說 | 試過嗎 |
| --- | --- | --- | --- |
| **Claude Code**<br>Anthropic | [code.claude.com](https://code.claude.com/docs/en/headless) | 你可以用自己的方案登入官方原版的 Claude Code。Anthropic 不允許開發者把請求轉走使用者的方案，所以對外公開的網站應該先問過 Anthropic。 **有不清楚的地方。** [2026-12-28](https://code.claude.com/docs/en/legal-and-compliance) | 真的程式加假的 AI |
| **Codex**<br>OpenAI | [learn.chatgpt.com](https://learn.chatgpt.com/docs/non-interactive-mode.md) | codex exec 用你原本的登入執行。OpenAI 建議自動化用 API key，並請遠端代管的 app 申請 Sign in with ChatGPT。 **有不清楚的地方。** [2026-12-28](https://learn.chatgpt.com/docs/auth.md) | 真的程式加假的 AI |
| **OpenCode**<br>Anomaly | [opencode.ai](https://opencode.ai/v1/docs/cli/) | OpenCode 是開源的（MIT），本來就可以由腳本執行。OpenCode 自家的模型（Zen、Go）依條款只限你自己使用，並禁止以程式擷取輸出；這是否包括 app 代你提問，並不清楚。你接上的其他 AI 仍依各家公司的規定。 **有不清楚的地方。** [2026-12-28](https://opencode.ai/legal/terms-of-service) | 真的程式加假的 AI |

## 自己電腦上的開源模型

| AI | 官方文件 | 規定怎麼說 | 試過嗎 |
| --- | --- | --- | --- |
| **Docker Model Runner**<br>Docker | [docs.docker.com](https://docs.docker.com/ai/model-runner/api-reference/) | 在你自己的電腦上執行。它所屬的 Docker Desktop 對個人、教學和小公司免費；員工達 250 人或年營收達 1,000 萬美元的公司，以及政府單位，需要付費方案。每個模型有自己的授權。 [2026-12-28](https://docs.docker.com/subscription/desktop-license/) | 還沒有 |
| **Lemonade**<br>Lemonade | [lemonade-server.ai](https://lemonade-server.ai/docs/api/openai/) | 免費的開源軟體（Apache 2.0），在你自己的電腦上執行。每個模型有自己的授權。 [2026-12-28](https://github.com/lemonade-sdk/lemonade) | 還沒有 |
| **llama.cpp**<br>ggml.org | [github.com](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md) | 免費的開源軟體（MIT），在你自己的電腦上執行。每個模型有自己的授權。 [2026-12-28](https://github.com/ggml-org/llama.cpp) | 還沒有 |
| **LM Studio**<br>LM Studio | [lmstudio.ai](https://lmstudio.ai/docs/developer/openai-compat) | 你自己和公司內部都能免費使用，透過它提供的本機伺服器。每個模型有自己的授權。 [2026-12-28](https://lmstudio.ai/app-terms) | 還沒有 |
| **LocalAI**<br>LocalAI | [localai.io](https://localai.io/docs/index.print.html) | 免費的開源軟體（MIT），在你自己的電腦上執行。每個模型有自己的授權。 [2026-12-28](https://github.com/mudler/LocalAI) | 還沒有 |
| **MLX LM**<br>MLX | [github.com](https://github.com/ml-explore/mlx-lm/blob/main/mlx_lm/SERVER.md) | 免費的開源軟體（MIT），在你自己的電腦上執行。每個模型有自己的授權。 [2026-12-28](https://github.com/ml-explore/mlx-lm) | 還沒有 |
| **Ollama**<br>Ollama | [docs.ollama.com](https://docs.ollama.com/api/openai-compatibility) | 在你自己電腦上跑的開源模型，每個模型有自己的授權。Ollama 雲端代跑的模型是另一項服務，有自己的規定。 [2026-12-28](https://ollama.com/terms) | 還沒有 |
| **SGLang**<br>SGLang | [docs.sglang.io](https://docs.sglang.io/docs/basic_usage/send_request) | 免費的開源軟體（Apache 2.0），在你自己的電腦上執行。每個模型有自己的授權。 [2026-12-28](https://github.com/sgl-project/sglang) | 還沒有 |
| **TextGen (text-generation-webui)**<br>TextGen | [github.com](https://github.com/oobabooga/textgen/wiki/12-%E2%80%90-OpenAI-API) | 免費的開源軟體（AGPL 3.0），在你自己的電腦上執行。每個模型有自己的授權。 [2026-12-28](https://github.com/oobabooga/textgen) | 還沒有 |
| **vLLM**<br>vLLM | [docs.vllm.ai](https://docs.vllm.ai/en/stable/serving/online_serving/openai_compatible_server/) | 免費的開源軟體（Apache 2.0），在你自己的電腦上執行。每個模型有自己的授權。 [2026-12-28](https://github.com/vllm-project/vllm) | 還沒有 |

## 用 API key，走官方 API

| AI | 官方文件 | 規定怎麼說 | 試過嗎 |
| --- | --- | --- | --- |
| **Baseten Model APIs**<br>Baseten | [docs.baseten.co](https://docs.baseten.co/reference/inference-api/chat-completions) | 條款是為公司寫的，接受的人是代表公司同意。不能轉售；Baseten 不會拿你送出的內容訓練模型；中國等地不能使用。 [2026-12-28](https://baseten.co/terms-and-conditions/) | 還沒有 |
| **Cerebras Inference**<br>Cerebras | [inference-docs.cerebras.ai](https://inference-docs.cerebras.ai/resources/openai) | API key 本來就是給其他程式用的。key 不能買賣或轉交。Cerebras 不會拿你送出的內容訓練模型；免費以外的部分由你預先付費。 [2026-12-28](https://cerebras.ai/terms-of-service) | 還沒有 |
| **Claude API**<br>Anthropic | [platform.claude.com](https://platform.claude.com/docs/en/api/messages) | API key 本來就是給其他程式用的。這份條款是給商業使用，不是給一般消費者。每個問題由你付費給 Anthropic。 [2026-12-28](https://www.anthropic.com/legal/commercial-terms) | 真的程式加假的 AI |
| **Cohere API**<br>Cohere | [docs.cohere.com](https://docs.cohere.com/docs/compatibility-api) | 只限商業用途，不能用於個人或家庭用途，key 也不能分享。Cohere 可能會用你送出的內容改進產品；中國、香港、澳門、俄羅斯等地不能使用。 [2026-12-28](https://cohere.com/saas-agreement) | 還沒有 |
| **DeepInfra**<br>DeepInfra | [docs.deepinfra.com](https://docs.deepinfra.com/api-reference/chat-completions/openai-chat-completions) | API key 本來就是給其他程式用的。key 不能分享，也不能轉售。DeepInfra 不會拿你送出的內容訓練模型，用多少由你付費。 [2026-12-28](https://deepinfra.com/terms) | 還沒有 |
| **DeepSeek API**<br>DeepSeek | [api-docs.deepseek.com](https://api-docs.deepseek.com/api/create-chat-completion) | API key 本來就是給其他程式用的。這把 key 只能你自己用，不能分享。費用從你在 DeepSeek 的餘額扣，適用中國大陸法律。 [2026-12-28](https://cdn.deepseek.com/policies/en-US/deepseek-open-platform-terms-of-service.html) | 還沒有 |
| **Gemini API**<br>Google | [ai.google.dev](https://ai.google.dev/gemini-api/docs/openai) | 給工作和商業用途，不是給一般消費者，而且要滿 18 歲。免費額度下，Google 會用你送出的內容改進產品，也可能有人工閱讀；付費後就不會，費用由你付給 Google。 [2026-12-28](https://ai.google.dev/gemini-api/terms) | 還沒有 |
| **Grok API**<br>SpaceXSI (xAI) | [docs.grok.com](https://docs.grok.com/developers/rest-api-reference/inference/chat-completions) | 這份條款是給商業使用，一般消費者用的 Grok App 另有條款。帳號憑證只能你自己用，你送出的內容不會拿去訓練模型，每個問題由你付費。 [2026-12-28](https://spacexsi.com/legal/terms-of-service-enterprise) | 還沒有 |
| **Groq API**<br>Groq | [console.groq.com](https://console.groq.com/docs/openai) | 給開發者和公司使用，不是給一般消費者，而且要滿 18 歲，也不能轉售。Groq 不會拿你送出的內容訓練模型。 [2026-12-28](https://console.groq.com/docs/legal/services-agreement) | 還沒有 |
| **Hugging Face Inference Providers**<br>Hugging Face | [huggingface.co](https://huggingface.co/docs/inference-providers/index) | 這種 token 本來就是給其他程式用的。用多少由你付費給 Hugging Face，它會把你的問題轉給實際執行該模型的公司。 [2026-12-28](https://huggingface.co/terms-of-service) | 還沒有 |
| **Kimi API**<br>Moonshot AI | [platform.kimi.ai](https://platform.kimi.ai/docs/api/chat) | API key 本來就是給其他程式用的。這把 key 只屬於你，不能買賣或轉交。Moonshot AI 可能會用你送出的內容改進服務，每個問題由你付費。 [2026-12-28](https://platform.kimi.ai/docs/agreement/modeluse) | 還沒有 |
| **Meta Model API**<br>Meta | [dev.meta.ai](https://dev.meta.ai/docs/protocols/chat-completions) | 費用由你付給 Meta，key 不能分享或買賣。個人能不能用並不清楚：條款是為商業用途寫的，除非 Meta 明確開放給一般消費者。中國、香港、俄羅斯等地不能使用。 **有不清楚的地方。** [2026-12-28](https://dev.meta.ai/legal/terms-of-service) | 還沒有 |
| **MiniMax API**<br>MiniMax | [platform.minimax.io](https://platform.minimax.io/docs/api-reference/text-openai-api) | API key 本來就是給其他程式用的。只能用在你自己的產品或專案，不能轉售。MiniMax 可能會用你送出的內容和回答來改進服務，用多少由你付多少。 [2026-12-28](https://platform.minimax.io/protocol/terms-of-service) | 還沒有 |
| **Mistral API**<br>Mistral AI | [docs.mistral.ai](https://docs.mistral.ai/api/endpoint/chat) | 這個 API 只提供給商業客戶，key 不能買賣或轉交。除非你在可以選擇的地方關掉，Mistral 可能會拿你送出的內容訓練模型。每個問題由你付費給 Mistral。 [2026-12-28](https://legal.mistral.ai/terms/commercial-terms-of-service) | 還沒有 |
| **Nebius Token Factory**<br>Nebius | [docs.tokenfactory.nebius.com](https://docs.tokenfactory.nebius.com/api-reference/inference/create-chat-completion) | 限工作、商業或研究用途，不能用於個人或家庭用途，而且要滿 18 歲。除非你自己開啟，送出的內容不會被保存。用多少由你付費給 Nebius。 [2026-12-28](https://docs.nebius.com/legal/agreement) | 還沒有 |
| **Novita AI**<br>Novita AI | [docs.novita.ai](https://docs.novita.ai/guides/llm-api) | API key 本來就是給其他程式用的。要滿 18 歲，付給 Novita 的費用不退。它不會拿你送出的內容訓練模型，但由其他公司執行的模型要看那些公司的規定。 [2026-12-28](https://novita.ai/legal/terms-of-service) | 還沒有 |
| **NVIDIA API Catalog**<br>NVIDIA | [docs.api.nvidia.com](https://docs.api.nvidia.com/nim/reference/llm-apis) | 沒有訂閱的話，只能用來試用和測試，不能用在正式工作。不要送出機密或個人資料：NVIDIA 可能會用你送出的內容改進產品和 AI 模型。 [2026-12-28](https://assets.ngc.nvidia.com/products/api-catalog/legal/NVIDIA%20API%20Trial%20Terms%20of%20Service.pdf) | 還沒有 |
| **Ollama Cloud**<br>Ollama | [docs.ollama.com](https://docs.ollama.com/api/openai-compatibility) | API key 本來就是給其他程式用的。要滿 18 歲。這些模型在 Ollama 那邊執行，不是在你的電腦上；它不會拿你送出的內容訓練模型。 [2026-12-28](https://ollama.com/terms) | 還沒有 |
| **OpenAI API**<br>OpenAI | [developers.openai.com](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create/) | API key 本來就是給其他程式用的。這把 key 只屬於你：OpenAI 不允許買賣或轉交。每個問題由你付費給 OpenAI。 [2026-12-28](https://openai.com/policies/services-agreement/) | 真的程式加假的 AI |
| **OpenRouter**<br>OpenRouter | [openrouter.ai](https://openrouter.ai/docs/api/reference/overview) | API key 本來就是給其他程式用的。費用從你預先購買的點數扣，不能轉售。OpenRouter 會把你的問題轉給其他公司的模型，其中有些可能會保留或拿去訓練。 [2026-12-28](https://openrouter.ai/terms) | 還沒有 |
| **SambaCloud**<br>SambaNova | [docs.sambanova.ai](https://docs.sambanova.ai/docs/en/features/openai-compatibility) | API key 本來就是給其他程式用的。不能轉售或提供給別人使用。SambaNova 每個月依你的用量從你的卡片扣款。 [2026-12-28](https://sambanova.ai/cloud-end-user-license-agreement) | 還沒有 |
| **SiliconFlow**<br>SiliconFlow | [docs.siliconflow.com](https://docs.siliconflow.com/en/api-reference/chat-completions/chat-completions) | 只能自己用，不能用於商業用途，中國大陸也不能使用；用多少由你付費。新加坡以外能不能用並不清楚：條款寫的是授權「在新加坡」使用。 **有不清楚的地方。** [2026-12-28](https://docs.siliconflow.com/en/legals/terms-of-service) | 還沒有 |
| **Together AI**<br>Together AI | [docs.together.ai](https://docs.together.ai/docs/inference/openai-compatibility) | API key 本來就是給其他程式用的。這項服務不能轉售。費用由你付給 Together AI，付了不退。 [2026-12-28](https://www.together.ai/terms-of-service) | 還沒有 |
| **Venice API**<br>Venice.ai | [docs.venice.ai](https://docs.venice.ai/api-reference/endpoint/chat/completions) | key 供你個人、非商業使用，不能轉售或轉交。Venice 不會拿你送出的內容訓練模型；費用由你付給它，付了不退。 [2026-12-28](https://venice.ai/legal/tos) | 還沒有 |
| **Vercel AI Gateway**<br>Vercel | [vercel.com](https://vercel.com/docs/ai-gateway/sdks-and-apis/openai-chat-completions) | 供你個人或公司內部使用，要滿 16 歲。費用從預先購買的點數扣；Vercel 會把你的問題轉給其他公司，也要遵守那些公司的規定。 [2026-12-28](https://vercel.com/legal/ai-product-terms) | 還沒有 |
| **Z.ai API**<br>Z.ai | [docs.z.ai](https://docs.z.ai/api-reference/llm/chat-completion) | API key 本來就是給其他程式用的。key 要自己保管好。費用預先付給 Z.ai，付了不退。Z.ai 表示不會拿 API 商業用戶送出的內容訓練模型。 [2026-12-28](https://docs.z.ai/legal-agreement/terms-of-use) | 還沒有 |

任何講 OpenAI 格式的服務，也可以在頁面上自己填網址加進來。少了哪一個？[加一個 adapter](https://github.com/limulidae/ai-porter/tree/main/adapters).
