# OpenRouter.ai Integration Guide

The AI Mock Data Generator now supports **OpenRouter.ai**, which gives you access to multiple LLM providers through a single API.

## 🚀 Quick Setup

### 1. Get an OpenRouter API Key

Visit https://openrouter.ai/keys and create an account to get your API key.

### 2. Configure Environment

Edit `apps/api/.env`:

```env
# OpenRouter Configuration
OPENAI_API_KEY=sk-or-v1-your-openrouter-api-key-here
OPENAI_BASE_URL=https://openrouter.ai/api/v1
OPENAI_MODEL=openai/gpt-3.5-turbo
```

### 3. Choose Your Model

OpenRouter supports many models. Update `OPENAI_MODEL`:

```env
# OpenAI Models (via OpenRouter)
OPENAI_MODEL=openai/gpt-3.5-turbo          # Fast & cheap
OPENAI_MODEL=openai/gpt-4-turbo            # Most capable

# Anthropic Claude
OPENAI_MODEL=anthropic/claude-3-haiku      # Fast & cheap
OPENAI_MODEL=anthropic/claude-3-sonnet     # Balanced
OPENAI_MODEL=anthropic/claude-3-opus       # Most capable

# Meta Llama
OPENAI_MODEL=meta-llama/llama-3-8b-instruct
OPENAI_MODEL=meta-llama/llama-3-70b-instruct

# Google Gemini
OPENAI_MODEL=google/gemini-pro
OPENAI_MODEL=google/gemini-pro-vision

# Mistral
OPENAI_MODEL=mistralai/mistral-7b-instruct
OPENAI_MODEL=mistralai/mixtral-8x7b-instruct
```

See all models: https://openrouter.ai/models

## 💡 Model Recommendations

### For Mock Data Generation

| Use Case         | Recommended Model                | Why                     |
| ---------------- | -------------------------------- | ----------------------- |
| **Best Value**   | `openai/gpt-3.5-turbo`           | Fast, cheap, reliable   |
| **Best Quality** | `anthropic/claude-3-opus`        | Most accurate, detailed |
| **Free Tier**    | `meta-llama/llama-3-8b-instruct` | Good quality, no cost   |
| **Fastest**      | `anthropic/claude-3-haiku`       | Quick responses         |

### Cost Comparison (per 1M tokens)

- **GPT-3.5 Turbo**: ~$0.50
- **Claude 3 Haiku**: ~$0.25
- **Llama 3 8B**: FREE
- **GPT-4 Turbo**: ~$10.00

## 🔧 Configuration Options

### Using OpenAI Directly (Original)

```env
OPENAI_API_KEY=sk-your-openai-key
# OPENAI_BASE_URL not set (uses default)
# OPENAI_MODEL not set (uses gpt-3.5-turbo)
```

### Using OpenRouter

```env
OPENAI_API_KEY=sk-or-v1-your-openrouter-key
OPENAI_BASE_URL=https://openrouter.ai/api/v1
OPENAI_MODEL=openai/gpt-3.5-turbo
```

### Using Azure OpenAI

```env
OPENAI_API_KEY=your-azure-key
OPENAI_BASE_URL=https://your-resource.openai.azure.com
OPENAI_MODEL=gpt-35-turbo
```

## 📊 Testing Different Models

You can easily test different models by changing the `OPENAI_MODEL` variable:

```bash
# Test with Claude
export OPENAI_MODEL=anthropic/claude-3-haiku
moon run api:dev

# Test with Llama (free!)
export OPENAI_MODEL=meta-llama/llama-3-8b-instruct
moon run api:dev

# Test with Gemini
export OPENAI_MODEL=google/gemini-pro
moon run api:dev
```

## 🐳 Docker Configuration

### Docker Compose

Update `docker-compose.yml`:

```yaml
api:
  environment:
    - OPENAI_API_KEY=${OPENAI_API_KEY}
    - OPENAI_BASE_URL=https://openrouter.ai/api/v1
    - OPENAI_MODEL=openai/gpt-3.5-turbo
```

### Dockerfile Build Args

```bash
docker build \
  --build-arg OPENAI_BASE_URL=https://openrouter.ai/api/v1 \
  --build-arg OPENAI_MODEL=anthropic/claude-3-haiku \
  -t ai-mocker-api:latest \
  ./apps/api
```

## 🔍 Troubleshooting

### Model Not Found

**Error:** `Model not found`

**Solution:** Check the model ID at https://openrouter.ai/models. Ensure you're using the correct format (e.g., `openai/gpt-3.5-turbo`, not just `gpt-3.5-turbo`).

### Authentication Error

**Error:** `Invalid authentication`

**Solution:**

- Verify your API key starts with `sk-or-v1-`
- Check your account has credits at https://openrouter.ai/credits

### Rate Limiting

**Error:** `Rate limit exceeded`

**Solution:**

- Add credits to your OpenRouter account
- Switch to a different model with higher limits
- Implement retry logic in your application

## 📈 Monitoring Usage

View your usage and costs at: https://openrouter.ai/activity

OpenRouter provides detailed analytics:

- Requests per model
- Cost per request
- Total spend
- Response times

## 🎯 Best Practices

1. **Start with free models** (Llama) for testing
2. **Use cheaper models** (Haiku, GPT-3.5) for production
3. **Reserve expensive models** (GPT-4, Claude Opus) for complex tasks
4. **Set spending limits** in OpenRouter dashboard
5. **Monitor costs** regularly via OpenRouter dashboard

## 🔗 Useful Links

- **OpenRouter Dashboard**: https://openrouter.ai/
- **API Keys**: https://openrouter.ai/keys
- **Available Models**: https://openrouter.ai/models
- **Pricing**: https://openrouter.ai/docs#models
- **Documentation**: https://openrouter.ai/docs

## 💰 Cost Optimization Tips

1. **Use the right model for the job**

   - Simple mock data: Use GPT-3.5 or Llama
   - Complex structures: Use Claude or GPT-4

2. **Cache responses** when possible

   - Same prompts generate similar data
   - Store generated schemas

3. **Optimize prompts**

   - Be specific to get better first-time results
   - Reduce unnecessary tokens

4. **Monitor spending**
   - Set up alerts in OpenRouter
   - Track costs per project

## 🆚 OpenAI vs OpenRouter

| Feature       | OpenAI Direct | OpenRouter  |
| ------------- | ------------- | ----------- |
| **Models**    | OpenAI only   | 100+ models |
| **Pricing**   | Fixed         | Competitive |
| **Setup**     | Simple        | Simple      |
| **Fallback**  | No            | Yes         |
| **Free Tier** | No            | Yes (Llama) |
| **Analytics** | Basic         | Detailed    |

## ✨ Example: Using Claude for Better JSON

Claude models are often better at generating structured data:

```env
OPENAI_MODEL=anthropic/claude-3-haiku
```

Then generate:

```
Prompt: "Generate 5 users with realistic data including name, email, age, city, and job title"
```

Claude typically provides:

- More realistic names and emails
- Age-appropriate job titles
- Real city names
- Consistent data relationships

---

**Ready to get started?** Get your OpenRouter API key at https://openrouter.ai/keys! 🚀
