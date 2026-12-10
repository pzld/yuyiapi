export default {
  byokPublic: {
    "navigation": "Site navigation",
    "guide": "Quickstart",
    "productName": "{siteName} · AI Gateway",
    "homeTitle": "Bring your provider keys",
    "homeTitleAccent": "and connect your models",
    "homeDescription": "Bring your provider API keys. Your app calls multiple models through one endpoint, and each provider bills you directly.",
    "requestExample": "Example request",
    "sendFirstRequest": "Send your first request",
    "providersTitle": "Supported providers",
    "providersDescription": "Connect keys from your preferred providers. Available models depend on your provider account’s access.",
    "workflowTitle": "Connect in three steps",
    "steps": {
      "prepare": {
        "title": "Get a provider key",
        "summary": "Enable API access with your chosen provider and have your API key and model ID ready."
      },
      "connect": {
        "title": "Set up your YuYi key",
        "summary": "Create a YuYi key, save your provider settings, and authorize the YuYi key for BYOK."
      },
      "request": {
        "title": "Send your first request",
        "summary": "List your available models, then send a chat request with one of the returned model IDs."
      }
    },
    "onThisPage": "On this page",
    "guideTitle": "Bring your own API key",
    "guideDescription": "Set up your provider key, list your models, and send your first chat request through YuYi.",
    "vendorKey": "Provider API key",
    "vendorKeyRole": "Issued by your model provider. Enter it in the provider settings in YuYi. Your provider bills you for model usage.",
    "yuyiKey": "YuYi key",
    "yuyiKeyRole": "Created in YuYi. Enter it in your app's API key field or use it in the Authorization header.",
    "createKey": "Select Create Key in the dashboard, enter a name, and save.",
    "saveProvider": "Select a provider and enter its API key and model IDs. You can enter one model ID per line.",
    "authorizeKey": "Authorize the key for BYOK, then copy the YuYi key from your key list.",
    "openKeys": "Manage API keys",
    "listInstruction": "Replace YOUR_YUYI_KEY with the YuYi key you copied and run the command in a terminal. Look for the model id values under data.",
    "chatInstruction": "In the same terminal, run the next command. Replace PROVIDER/MODEL_ID with the full model ID returned above, including the provider prefix.",
    "clientBase": "Use this Base URL in your client",
    "copyCommand": "Copy {label} command",
    "troubleshooting": "Common errors",
    "errors": {
      "401": "Check that your YuYi key is correct and active. Chat requests can also return an authentication error from the provider.",
      "403": "Check that the YuYi key is authorized for BYOK and that your IP is allowed.",
      "404": "Copy the full ID from your model list and check that the provider still offers the model to your account.",
      "429": "Check rate and concurrency limits in YuYi and at your provider, then retry."
    },
    "usageHint": "When the provider reports usage, the BYOK dialog shows token and cache statistics. See your provider's invoice for charges."
  },
  apiQuickstart: {
    title: 'API quickstart',
    description: 'Create an API key, connect a model to your app or coding tool, and verify your first request in the usage log.',
    createKey: 'Create a key and choose a group',
    chooseGroup: 'Sign in, open API Keys, and select Create Key. Pick your model, then choose a group that offers it. The group determines which models and endpoints this key can use.',
    checkAccess: 'Check the group’s billing type. Pay-as-you-go groups require an available balance. Subscription groups require an active subscription for that group. If you can’t select a group, check your account access or subscription.',
    copyKey: 'Save and copy your YuYi API key. Store it in an environment variable or a secret manager and keep it out of your code repository.',
    openPurchase: 'View billing options',
    connectClient: 'Connect a client',
    clientSetup: 'Select Use Key in the key list. Choose your client and OS, then use the Base URL and API key shown there. Follow that panel for Claude Code, Codex, Gemini CLI, and OpenCode.',
    ccSwitch: 'If CC Switch is installed, select Import to CCS next to your key, then follow the prompts to import and activate the profile.',
    firstRequest: 'Send your first API request',
    listInstruction: 'These examples use Bash or Zsh. Replace YOUR_YUYI_KEY with your YuYi key. For groups that support /v1, run the command below and find a model id under data. If Use Key shows a dedicated URL, use that URL.',
    requestInstruction: 'Choose a protocol supported by your group and replace YOUR_MODEL_ID with the full model ID. Run the example in the same terminal. For Gemini native or other dedicated protocols, follow the configuration in Use Key.',
    protocol: 'API protocol',
    result: 'Once the JSON response contains a model reply, look up the request in your usage log.',
    checkUsage: 'Check usage and costs',
    usageHint: 'Filter the usage log by key and time to check the model, input and output tokens, cache usage, and cost. For subscription limits, see My Subscriptions.',
    troubleshooting: 'Troubleshoot a request',
    errors: {
      '401': 'Check the authentication header and make sure the key is complete, active, and unexpired.',
      '403': 'Use the returned error code to check group access, IP restrictions, balance, and subscription status.',
      '404': 'Check the Base URL for mistakes or a duplicate /v1, then confirm the endpoint and full model ID are available to your group.',
      '429': 'Check rate, concurrency, and usage limits. For rate or concurrency limits, reduce parallel requests and retry after a short wait.',
      '503': 'The group may have no upstream capacity available. Retry later or ask the site administrator to check the group.',
    },
  },
  batchImageGuide: {
    title: 'Batch Image Generation',
    description: 'Submit multiple prompts in one job and download the generated images when complete'
  },
  // Home Page
  home: {
    byokStart: 'Connect a provider',
    viewDocs: 'View Documentation',
    docs: 'Docs',
    switchToLight: 'Switch to Light Mode',
    switchToDark: 'Switch to Dark Mode',
    dashboard: 'Dashboard',
    login: 'Login',
    getStarted: 'Get Started',
    freeRegistration: 'Sign up for free',
    signupCredit: 'Get {amount} in trial credit with email signup',
    oneClickSetup: 'One-click setup with CC Switch',
    goToDashboard: 'Go to Dashboard',
    // User-focused value proposition
    heroSubtitle: 'Connect models.',
    heroAccent: 'Control usage.',
    requestExample: 'API request example',
    heroDescription: 'Access models available through YuYiAPI, manage keys and quotas by project, and review request history.',
    tags: {
      subscriptionToApi: 'Groups and API keys',
      stickySession: 'Session Persistence',
      realtimeBilling: 'Pay As You Go'
    },
    // Pain points section
    painPoints: {
      title: 'Sound Familiar?',
      items: {
        expensive: {
          title: 'High Subscription Costs',
          desc: 'Paying for multiple AI subscriptions that add up every month'
        },
        complex: {
          title: 'Account Chaos',
          desc: 'Managing scattered accounts and API keys across different platforms'
        },
        unstable: {
          title: 'Service Interruptions',
          desc: 'Single accounts hitting rate limits and disrupting your workflow'
        },
        noControl: {
          title: 'No Usage Control',
          desc: "Can't track where your money goes or limit team member usage"
        }
      }
    },
    // Solutions section
    solutions: {
      title: 'We Solve These Problems',
      subtitle: 'Three simple steps to stress-free AI access'
    },
    features: {
      unifiedGateway: 'Model access by group',
      unifiedGatewayDesc: 'Browse available models and channels, then create an API key for your project and choose its group.',
      multiAccount: 'Upstream account routing',
      multiAccountDesc: 'Route requests across upstream accounts with load balancing and failover configured by group.',
      balanceQuota: 'Usage and quota limits',
      balanceQuotaDesc: 'Review requests and usage by API key, and set a quota limit for each project.'
    },
    // Comparison section
    comparison: {
      title: 'Why Choose Us?',
      headers: {
        feature: 'Comparison',
        official: 'Official Subscriptions',
        us: 'Our Platform'
      },
      items: {
        pricing: {
          feature: 'Pricing',
          official: 'Fixed monthly fee, pay even if unused',
          us: 'Pay only for what you use'
        },
        models: {
          feature: 'Model Selection',
          official: 'Single provider only',
          us: 'Switch between models freely'
        },
        management: {
          feature: 'Account Management',
          official: 'Manage each service separately',
          us: 'Unified key, one dashboard'
        },
        stability: {
          feature: 'Stability',
          official: 'Single account rate limits',
          us: 'Multi-account pool, auto-failover'
        },
        control: {
          feature: 'Usage Control',
          official: 'Not available',
          us: 'Quotas & detailed analytics'
        }
      }
    },
    supportedPlatforms: {
      title: 'Supported platforms',
      description: 'The gateway has built-in integrations for these platforms. Available models depend on the site configuration.',
    },
    // CTA section
    cta: {
      title: 'Ready to Get Started?',
      description: 'Sign up now and get free trial credits to experience seamless AI access',
      button: 'Sign Up Free'
    },
    footer: {
      allRightsReserved: 'All rights reserved.'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'API Key Usage',
    subtitle: 'Enter your API Key to view real-time spending and usage status',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: 'Query',
    querying: 'Querying...',
    privacyNote: 'Your Key is processed locally in the browser and will not be stored',
    dateRange: 'Date Range:',
    dateRangeToday: 'Today',
    dateRange7d: '7 Days',
    dateRange30d: '30 Days',
    dateRange90d: '90 Days',
    dateRangeCustom: 'Custom',
    apply: 'Apply',
    used: 'Used',
    detailInfo: 'Detail Information',
    tokenStats: 'Token Statistics',
    dailyDetail: 'Daily Detail',
    modelStats: 'Model Usage Statistics',
    // Table headers
    date: 'Date',
    model: 'Model',
    requests: 'Requests',
    inputTokens: 'Input Tokens',
    outputTokens: 'Output Tokens',
    cacheCreationTokens: 'Cache Creation',
    cacheReadTokens: 'Cache Read',
    cacheWriteTokens: 'Cache Write',
    totalTokens: 'Total Tokens',
    cost: 'Cost',
    // Status
    quotaMode: 'Key Quota Mode',
    walletBalance: 'Wallet Balance',
    // Ring card titles
    totalQuota: 'Total Quota',
    limit5h: '5-Hour Limit',
    limitDaily: 'Daily Limit',
    limit7d: '7-Day Limit',
    limitWeekly: 'Weekly Limit',
    limitMonthly: 'Monthly Limit',
    // Detail rows
    remainingQuota: 'Remaining Quota',
    expiresAt: 'Expires At',
    todayExpires: '(expires today)',
    daysLeft: '({days} days)',
    usedQuota: 'Used Quota',
    resetNow: 'Resetting soon',
    subscriptionType: 'Subscription Type',
    billingType: 'Billing Type',
    subscriptionExpires: 'Subscription Expires',
    // Usage stat cells
    todayRequests: 'Today Requests',
    todayInputTokens: 'Today Input',
    todayOutputTokens: 'Today Output',
    todayTokens: 'Today Tokens',
    todayCacheCreation: 'Today Cache Creation',
    todayCacheRead: 'Today Cache Read',
    todayCost: 'Today Cost',
    rpmTpm: 'RPM / TPM',
    totalRequests: 'Total Requests',
    totalInputTokens: 'Total Input',
    totalOutputTokens: 'Total Output',
    totalTokensLabel: 'Total Tokens',
    totalCacheCreation: 'Total Cache Creation',
    totalCacheRead: 'Total Cache Read',
    totalCost: 'Total Cost',
    avgDuration: 'Avg Duration',
    // Messages
    enterApiKey: 'Please enter an API Key',
    querySuccess: 'Query successful',
    queryFailed: 'Query failed',
    queryFailedRetry: 'Query failed, please try again later',
    noDailyUsage: 'No daily usage data',
  },

  // Setup Wizard
  setup: {
    title: 'YuYiAPI Setup',
    description: 'Configure your YuYiAPI instance',
    database: {
      title: 'Database Configuration',
      description: 'Connect to your PostgreSQL database',
      host: 'Host',
      port: 'Port',
      username: 'Username',
      password: 'Password',
      databaseName: 'Database Name',
      sslMode: 'SSL Mode',
      passwordPlaceholder: 'Password',
      ssl: {
        disable: 'Disable',
        require: 'Require',
        verifyCa: 'Verify CA',
        verifyFull: 'Verify Full'
      }
    },
    redis: {
      title: 'Redis Configuration',
      description: 'Connect to your Redis server',
      host: 'Host',
      port: 'Port',
      username: 'Username (optional)',
      password: 'Password (optional)',
      database: 'Database',
      usernamePlaceholder: 'Leave empty for default user',
      passwordPlaceholder: 'Password',
      enableTls: 'Enable TLS',
      enableTlsHint: 'Use TLS when connecting to Redis (public CA certs)'
    },
    admin: {
      title: 'Admin Account',
      description: 'Create your administrator account',
      email: 'Email',
      password: 'Password',
      confirmPassword: 'Confirm Password',
      passwordPlaceholder: 'Min 8 characters',
      confirmPasswordPlaceholder: 'Confirm password',
      passwordMismatch: 'Passwords do not match'
    },
    ready: {
      title: 'Ready to Install',
      description: 'Review your configuration and complete setup',
      database: 'Database',
      redis: 'Redis',
      adminEmail: 'Admin Email'
    },
    status: {
      testing: 'Testing...',
      success: 'Connection Successful',
      testConnection: 'Test Connection',
      installing: 'Installing...',
      completeInstallation: 'Complete Installation',
      completed: 'Installation completed!',
      redirecting: 'Redirecting to login page...',
      restarting: 'Service is restarting, please wait...',
      timeout: 'Service restart is taking longer than expected. Please refresh the page manually.'
    }
  },

  // Common
}
