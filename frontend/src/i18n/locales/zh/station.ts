// SEERCAT-CUSTOM(ui-theme)
export default {
  station: {
    // SEERCAT-CUSTOM(seo): match the default HTML and localize the browser tab.
    seoTitle: '多模型 AI API 中转站',
    seoDescription: '通过一个 API 接入 GPT、Claude、Gemini 和 Grok，按实际用量付费。查看 Claude Code 和 Codex 接入教程，创建密钥并跟踪用量。',
    newPassword: '设置密码',
    repeatPassword: '再次输入',
    artAlt: '金色轨道环绕着一座悬浮在行星上空的信号中继站',
    backHome: '返回首页',
    nav: { steps: '接入流程', guide: '新手教程', faq: '常见问题' },
    headline: '一个接口，',
    emphasis: '调用多种模型',
    intro: '用同一把 API 密钥调用 Claude、GPT、Gemini 和 Grok，按实际用量付费。',
    getKey: '领取密钥',
    seeGuide: '看新手教程',
    endpoint: '接口地址',
    copy: '复制',
    copied: '已复制',
    copyFailed: '请手动复制',
    tune: '接收下一条电台消息',
    talk: {
      night: '夜班电台收到信号。写完这一段，记得休息。',
      morning: '早上好。欢迎接入轨道中继站。',
      day: '这里是轨道中继站，欢迎接入。',
      evening: '晚上好。轨道电台收到你的信号了。',
      endpoint: '接口地址就在下方，点击即可复制。',
      group: '创建密钥时，选好要调用的模型分组。',
      key: '请妥善保管密钥，别把它提交到代码仓库。'
    },
    steps: {
      title: '四步接入模型',
      lead: '从注册账号到发出第一次请求。',
      ticket: '登船证',
      ticketDesc: '用邮箱注册账号，进入控制台。',
      energy: '能量罐',
      energyDesc: '在线充值，或使用兑换码。',
      key: '舱门钥匙',
      keyDesc: '选好模型分组，创建密钥并保存。',
      terminal: '终端机',
      terminalDesc: '填入地址和密钥，发一句“你好”。'
    },
    guide: {
      title: '新手教程',
      lead: '选一个你在用的工具，照着三步做就行。',
      client: '工具',
      system: '电脑系统',
      install: '安装',
      setup: '填配置',
      start: '试一下',
      claude: {
        about: '在终端里写代码',
        install: '先装好 Node.js，再打开终端运行这行命令。',
        setup: '没有这个文件就新建一个，把 sk-... 换成你的密钥。密钥要选 Claude 分组。',
        start: '进入项目文件夹，运行命令，发一句“你好”。'
      },
      codex: {
        about: '在终端里写代码',
        install: '先装好 Node.js，再打开终端运行这行命令。',
        setup: '没有这个文件就新建一个，把 sk-... 换成你的密钥。密钥要选 OpenAI 分组。',
        start: '进入项目文件夹，运行命令，发一句“你好”。'
      },
      cherry: {
        about: '在电脑上聊天',
        install: '到官网下载安装包，装好后打开。',
        setup: '打开“设置”里的“模型服务”，添加一个提供商，照着下面填。',
        start: '添加你想用的模型，新建对话，发一句“你好”。',
        type: '提供商类型',
        address: 'API 地址',
        key: 'API 密钥'
      },
      ccs: {
        about: '导入配置，不用手填',
        install: '到 GitHub 的发布页下载，装好后打开一次。',
        setup: '点击导入后，按提示选择客户端或传输方式。Composite 分组可选 Claude Code、Codex CLI (HTTP) 或 Gemini CLI。',
        start: '在 CC Switch 里启用刚导入的配置，再打开对应的客户端。',
        open: '打开',
        openValue: 'API 密钥',
        press: '点击',
        pressValue: '导入到 CCS',
        choose: '确认',
        chooseValue: '允许浏览器打开 CC Switch'
      }
    },
    faq: {
      artAlt: '沙丘上的射电望远镜正在接收信号',
      title: '常见问题',
      group: {
        q: '创建密钥时，分组怎么选？',
        a: '看你用什么工具。Claude Code 选 Claude 分组，Codex 选 OpenAI 分组，Gemini CLI 选 Gemini 分组。选错了不用重建，在密钥列表里点分组就能换。'
      },
      topUp: {
        q: '怎么充值？',
        a: '登录后打开“兑换”，输入兑换码。如果左侧菜单里有“充值/订阅”，也可以在线付款。'
      },
      lostKey: {
        q: '密钥忘记保存了怎么办？',
        a: '在“API 密钥”里可以随时再复制。如果担心密钥被别人看到，就删掉它，重新建一个。'
      },
      invalidKey: {
        q: '提示 Invalid API key（401）？',
        a: '先看密钥有没有复制完整，前后有没有多余的空格。再确认地址填的是本站，密钥没有被停用或删除。'
      },
      balance: {
        q: '提示 Insufficient account balance（403）？',
        a: '账户余额用完了，充值后就能继续用。如果提示没有可用订阅，说明这个分组需要先订阅，或者换一个按量计费的分组。'
      },
      busy: {
        q: '提示 No available accounts（503）？',
        a: '这个分组暂时没有空闲的账号。等一会儿再试，或者在密钥列表里换一个分组。'
      },
      limit: {
        q: '提示 429，请求太多？',
        a: '可能是短时间内请求太快，也可能是密钥设置的额度用完了。先等一分钟再试，还是不行就到“API 密钥”里看看额度。'
      },
      reopen: {
        q: '昨天还能用，重开终端就不行了？',
        a: '直接在终端里填的配置，关掉窗口就没了。在后台点“使用密钥”，把配置存进它给出的文件里，以后就不用重复填写。'
      },
      usage: {
        q: '在哪里看花了多少？',
        a: '打开“使用记录”，每次请求用了什么模型、多少 Token、扣了多少，都能看到。'
      },
      mail: {
        q: '收不到验证码或重设密码的邮件？',
        a: '先看看垃圾邮件，再检查邮箱有没有填错。都没问题的话，等一会儿重新发送。'
      }
    },
    end: { title1: '准备好了吗？', title2: '发出第一次请求' },
    pass: {
      title: '登船证',
      newcomer: '新乘客',
      route: '航线',
      routeValue: '地面 → 轨道中继站',
      date: '登船日期',
      stamp: '准予登船'
    }
  }
}
