export default {
  byokPublic: {
    "navigation": "站点导航",
    "guide": "新手引导",
    "productName": "{siteName} · AI 网关",
    "homeTitle": "自带厂商 Key",
    "homeTitleAccent": "接入你常用的模型",
    "homeDescription": "接入你已有的厂商 API Key，应用用同一个地址调用多个模型，模型费用由各厂商直接结算。",
    "requestExample": "请求示例",
    "sendFirstRequest": "发出第一次请求",
    "providersTitle": "可接入的模型厂商",
    "providersDescription": "接入国内外厂商的 API Key。可用模型取决于你的厂商账号权限。",
    "workflowTitle": "三步完成接入",
    "steps": {
      "prepare": {
        "title": "准备厂商 Key",
        "summary": "在想用的模型厂商开通 API，准备厂商 API Key 和模型 ID。"
      },
      "connect": {
        "title": "配置并授权羽翼 Key",
        "summary": "在羽翼控制台创建 Key，保存厂商配置，再为这把羽翼 Key 开启接入权限。"
      },
      "request": {
        "title": "发出第一次请求",
        "summary": "先查询可用模型，再用返回的模型 ID 发起一次对话。"
      }
    },
    "onThisPage": "本页目录",
    "guideTitle": "自带 Key 接入指南",
    "guideDescription": "从准备厂商密钥开始，用羽翼 API 查到模型并完成第一次对话。",
    "vendorKey": "厂商 API Key",
    "vendorKeyRole": "由模型厂商提供，填在羽翼控制台的厂商配置里。模型费用进入对应厂商账单。",
    "yuyiKey": "羽翼 Key",
    "yuyiKeyRole": "由羽翼控制台创建，填在应用的 API Key 字段或请求的 Authorization 头中。",
    "createKey": "在控制台点击「创建密钥」，输入名称并保存。",
    "saveProvider": "选择厂商，填入厂商 Key 和模型 ID。多个模型 ID 可以每行填一个。",
    "authorizeKey": "点击「授权此 Key」，再从密钥列表复制羽翼 Key。",
    "openKeys": "前往密钥管理",
    "listInstruction": "先把 YOUR_YUYI_KEY 换成复制的羽翼 Key，再在终端执行以下命令，查看 data 中的模型 id。",
    "chatInstruction": "在同一终端运行下一条命令，把 PROVIDER/MODEL_ID 换成上一步返回的完整模型 ID，保留厂商前缀。",
    "clientBase": "客户端的 Base URL 填写",
    "copyCommand": "复制 {label} 命令",
    "troubleshooting": "常见错误",
    "errors": {
      "401": "检查羽翼 Key 是否填对、是否有效。聊天请求也可能收到厂商的鉴权错误。",
      "403": "检查这把羽翼 Key 是否已授权自带 Key 接入，以及它的 IP 访问限制。",
      "404": "从模型列表复制完整 ID，并检查该模型在厂商侧是否仍可用。",
      "429": "检查平台或厂商的请求频率和并发限制，并稍后重试。"
    },
    "usageHint": "厂商返回用量时，可以在自带 Key 接入窗口查看 Token 和缓存统计。费用以厂商账单为准。"
  },
  apiQuickstart: {
    title: 'API 接入指南',
    description: '从创建密钥开始，把模型接入应用或编码工具，再到控制台核对第一笔用量。',
    createKey: '创建密钥并选择分组',
    chooseGroup: '登录后打开「API 密钥」，点击「创建密钥」。先确认要用的模型，再选择提供该模型的分组。分组决定这把密钥可以走哪些模型和接口。',
    checkAccess: '按分组的计费方式准备额度。按量分组需要可用余额，订阅分组需要该分组的有效订阅。分组不可选时，先确认你的账号权限或订阅。',
    copyKey: '保存后复制羽翼 API 密钥。把它存到本地环境变量或密钥管理工具，避免提交到代码仓库。',
    openPurchase: '查看充值与订阅',
    connectClient: '接入客户端',
    clientSetup: '在密钥列表点击「使用密钥」。按分组支持的客户端和系统复制配置，使用弹窗给出的 Base URL 与 API Key。Claude Code、Codex、Gemini CLI 和 OpenCode 的配置方式以该弹窗为准。',
    ccSwitch: '已安装 CC Switch 时，可在密钥右侧点击「导入到 CCS」，按提示完成导入并切换到该配置。',
    firstRequest: '发送第一条 API 请求',
    listInstruction: '以下是 Bash 或 Zsh 的示例。把 YOUR_YUYI_KEY 换成自己的羽翼密钥。对支持 /v1 的分组，先运行下面的命令，从 data 里找到模型的 id。若「使用密钥」显示了专用地址，请使用那个地址。',
    requestInstruction: '按分组支持的协议选择示例，把 YOUR_MODEL_ID 替换成完整模型 ID，再在同一个终端执行。使用 Gemini 原生或其他专用协议时，请按「使用密钥」里的配置操作。',
    protocol: '接口协议',
    result: '收到包含模型回复的 JSON 后，可以到用量记录核对这次请求。',
    checkUsage: '核对用量与费用',
    usageHint: '在「用量记录」按密钥和时间筛选，核对请求使用的模型、输入与输出 Token、缓存用量和费用。使用订阅时，也可以到「我的订阅」查看额度。',
    troubleshooting: '常见错误怎么查',
    errors: {
      '401': '检查请求头、密钥是否完整，以及密钥是否已启用或过期。',
      '403': '根据返回的错误码核对分组权限、IP 限制、余额和订阅状态。',
      '404': '检查 Base URL 有没有写错或重复了 /v1，再确认所用接口和完整模型 ID 都适用于这个分组。',
      '429': '检查频率、并发或额度限制。频率或并发触顶时，降低并发并稍后重试。',
      '503': '分组可能暂时没有可用上游。稍后重试，或联系站点管理员确认分组状态。',
    },
  },
  batchImageGuide: {
    title: '图片批量生成',
    description: '一次提交多条提示词，任务完成后可统一下载图片结果'
  },
  // Home Page
  home: {
    byokStart: '开始接入',
    viewDocs: '查看文档',
    docs: '文档',
    switchToLight: '切换到浅色模式',
    switchToDark: '切换到深色模式',
    dashboard: '控制台',
    login: '登录',
    getStarted: '立即开始',
    freeRegistration: '免费注册',
    signupCredit: '邮箱注册赠送 {amount} 站内试用额度',
    oneClickSetup: 'CC Switch 一键配置',
    goToDashboard: '进入控制台',
    // 新增：面向用户的价值主张
    heroSubtitle: '多模型轻松接，',
    heroAccent: '用量心中有数。',
    requestExample: 'API 请求示例',
    heroDescription: '通过羽翼接入平台提供的模型，按项目管理密钥和额度，随时查看调用记录。',
    tags: {
      subscriptionToApi: '分组与密钥',
      stickySession: '会话保持',
      realtimeBilling: '按量计费'
    },
    // 用户痛点区块
    painPoints: {
      title: '你是否也遇到这些问题？',
      items: {
        expensive: {
          title: '订阅费用高',
          desc: '每个 AI 服务都要单独订阅，每月支出越来越多'
        },
        complex: {
          title: '多账号难管理',
          desc: '不同平台的账号、密钥分散各处，管理起来很麻烦'
        },
        unstable: {
          title: '服务不稳定',
          desc: '单一账号容易触发限制，影响正常使用'
        },
        noControl: {
          title: '用量无法控制',
          desc: '不知道钱花在哪了，也无法限制团队成员的使用'
        }
      }
    },
    // 解决方案区块
    solutions: {
      title: '我们帮你解决',
      subtitle: '简单三步，开始省心使用 AI'
    },
    features: {
      unifiedGateway: '按分组接入模型',
      unifiedGatewayDesc: '查看可用模型和渠道，为项目创建密钥并选择相应分组。',
      multiAccount: '上游账号调度',
      multiAccountDesc: '平台按分组配置调度上游账号，支持负载均衡和故障切换。',
      balanceQuota: '查看用量与额度',
      balanceQuotaDesc: '按密钥查看调用记录和用量，为项目设置额度上限。'
    },
    // 优势对比
    comparison: {
      title: '为什么选择我们？',
      headers: {
        feature: '对比项',
        official: '官方订阅',
        us: '本平台'
      },
      items: {
        pricing: {
          feature: '付费方式',
          official: '固定月费，用不完也付',
          us: '按量付费，用多少付多少'
        },
        models: {
          feature: '模型选择',
          official: '单一服务商',
          us: '多模型随意切换'
        },
        management: {
          feature: '账号管理',
          official: '每个服务单独管理',
          us: '统一密钥，一站管理'
        },
        stability: {
          feature: '服务稳定性',
          official: '单账号易触发限制',
          us: '多账号池，自动切换'
        },
        control: {
          feature: '用量控制',
          official: '无法限制',
          us: '可设配额、查明细'
        }
      }
    },
    supportedPlatforms: {
      title: '支持接入的平台',
      description: '羽翼网关内置以下平台的接入支持，具体可用模型由站点配置决定。',
    },
    // CTA 区块
    cta: {
      title: '准备好开始了吗？',
      description: '注册即可获得免费试用额度，体验一站式 AI 服务',
      button: '免费注册'
    },
    footer: {
      allRightsReserved: '保留所有权利。'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'API Key 用量查询',
    subtitle: '输入您的 API Key 以查看实时消费金额与使用状态',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: '查询',
    querying: '查询中...',
    privacyNote: '您的 Key 仅在浏览器本地处理，不会被存储',
    dateRange: '统计范围:',
    dateRangeToday: '今日',
    dateRange7d: '7 天',
    dateRange30d: '30 天',
    dateRange90d: '90 天',
    dateRangeCustom: '自定义',
    apply: '应用',
    used: '已使用',
    detailInfo: '详细信息',
    tokenStats: 'Token 统计',
    dailyDetail: '按日明细',
    modelStats: '模型用量统计',
    // Table headers
    date: '日期',
    model: '模型',
    requests: '请求数',
    inputTokens: '输入 Tokens',
    outputTokens: '输出 Tokens',
    cacheCreationTokens: '缓存创建',
    cacheReadTokens: '缓存读取',
    cacheWriteTokens: '缓存写入',
    totalTokens: '总 Tokens',
    cost: '费用',
    // Status
    quotaMode: 'Key 限额模式',
    walletBalance: '钱包余额',
    // Ring card titles
    totalQuota: '总额度',
    limit5h: '5 小时限额',
    limitDaily: '日限额',
    limit7d: '7 天限额',
    limitWeekly: '周限额',
    limitMonthly: '月限额',
    // Detail rows
    remainingQuota: '剩余额度',
    expiresAt: '过期时间',
    todayExpires: '(今日到期)',
    daysLeft: '({days} 天)',
    usedQuota: '已用额度',
    resetNow: '即将重置',
    subscriptionType: '订阅类型',
    billingType: '计费方式',
    subscriptionExpires: '订阅到期',
    // Usage stat cells
    todayRequests: '今日请求',
    todayInputTokens: '今日输入',
    todayOutputTokens: '今日输出',
    todayTokens: '今日 Tokens',
    todayCacheCreation: '今日缓存创建',
    todayCacheRead: '今日缓存读取',
    todayCost: '今日费用',
    rpmTpm: 'RPM / TPM',
    totalRequests: '累计请求',
    totalInputTokens: '累计输入',
    totalOutputTokens: '累计输出',
    totalTokensLabel: '累计 Tokens',
    totalCacheCreation: '累计缓存创建',
    totalCacheRead: '累计缓存读取',
    totalCost: '累计费用',
    avgDuration: '平均耗时',
    // Messages
    enterApiKey: '请输入 API Key',
    querySuccess: '查询成功',
    queryFailed: '查询失败',
    queryFailedRetry: '查询失败，请稍后重试',
    noDailyUsage: '暂无按日用量数据',
  },

  // Setup Wizard
  setup: {
    title: 'YuYiAPI 安装向导',
    description: '配置您的 YuYiAPI 实例',
    database: {
      title: '数据库配置',
      description: '连接到您的 PostgreSQL 数据库',
      host: '主机',
      port: '端口',
      username: '用户名',
      password: '密码',
      databaseName: '数据库名称',
      sslMode: 'SSL 模式',
      passwordPlaceholder: '密码',
      ssl: {
        disable: '禁用',
        require: '要求',
        verifyCa: '验证 CA',
        verifyFull: '完全验证'
      }
    },
    redis: {
      title: 'Redis 配置',
      description: '连接到您的 Redis 服务器',
      host: '主机',
      port: '端口',
      username: '用户名（可选）',
      password: '密码（可选）',
      database: '数据库',
      usernamePlaceholder: '默认用户留空',
      passwordPlaceholder: '密码',
      enableTls: '启用 TLS',
      enableTlsHint: '连接 Redis 时使用 TLS（公共 CA 证书）'
    },
    admin: {
      title: '管理员账户',
      description: '创建您的管理员账户',
      email: '邮箱',
      password: '密码',
      confirmPassword: '确认密码',
      passwordPlaceholder: '至少 8 个字符',
      confirmPasswordPlaceholder: '确认密码',
      passwordMismatch: '密码不匹配'
    },
    ready: {
      title: '准备安装',
      description: '检查您的配置并完成安装',
      database: '数据库',
      redis: 'Redis',
      adminEmail: '管理员邮箱'
    },
    status: {
      testing: '测试中...',
      success: '连接成功',
      testConnection: '测试连接',
      installing: '安装中...',
      completeInstallation: '完成安装',
      completed: '安装完成！',
      redirecting: '正在跳转到登录页面...',
      restarting: '服务正在重启，请稍候...',
      timeout: '服务重启时间超出预期，请手动刷新页面。'
    }
  },

  // Common
}
