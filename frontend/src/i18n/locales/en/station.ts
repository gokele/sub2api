// SEERCAT-CUSTOM(ui-theme)
export default {
  station: {
    artAlt: 'A space cat on duty behind the counter of an orbital supply station',
    backHome: 'Back to home',
    nav: { steps: 'How it works', guide: 'Guide', faq: 'FAQ' },
    night: { line1: 'Open all night,', line2: 'fully stocked', hello: 'Still coding?' },
    morning: { line1: 'Good morning,', line2: 'we are open', hello: 'Fill up, then get to work.' },
    noon: { line1: 'Lunchtime,', line2: 'still serving', hello: 'Had lunch yet?' },
    afternoon: { line1: 'Good afternoon,', line2: 'come on in', hello: 'What can I get you?' },
    evening: { line1: 'Good evening,', line2: 'open tonight', hello: 'Done for the day?' },
    intro: 'One key for Claude, GPT, Gemini and Grok. Pay only for what you use.',
    getKey: 'Get a key',
    seeGuide: 'Read the guide',
    endpoint: 'Endpoint',
    copy: 'Copy',
    copied: 'Copied',
    copyFailed: 'Copy manually',
    pokeCat: 'Say hello to the space cat',
    talk: { full: 'Energy cells are full.', swap: 'Account down? I will swap it.', key: 'Keep your key safe.', meow: 'Meow.' },
    steps: {
      title: 'Four supplies and you are ready to go',
      lead: 'Four steps from sign-up to your first request.',
      ticket: 'Boarding pass',
      ticketDesc: 'Sign up with your email and open the console.',
      energy: 'Energy cell',
      energyDesc: 'Top up online or redeem a code.',
      key: 'Hatch key',
      keyDesc: 'Pick a model group, create a key and save it.',
      terminal: 'Terminal',
      terminalDesc: 'Enter the endpoint and key, then say hello.'
    },
    guide: {
      title: 'Getting started',
      lead: 'Pick the tool you use and follow three steps.',
      client: 'Tool',
      system: 'Operating system',
      install: 'Install',
      setup: 'Configure',
      start: 'Try it',
      claude: {
        about: 'Code in your terminal',
        install: 'Install Node.js first, then run this in a terminal.',
        setup: 'Create the file if it does not exist and replace sk-... with your key. Use a key from a Claude group.',
        start: 'Go to your project folder, run the command and say hi.'
      },
      codex: {
        about: 'Code in your terminal',
        install: 'Install Node.js first, then run this in a terminal.',
        setup: 'Create the file if it does not exist and replace sk-... with your key. Use a key from an OpenAI group.',
        start: 'Go to your project folder, run the command and say hi.'
      },
      cherry: {
        about: 'Chat on your desktop',
        install: 'Download it from the official site, then open it.',
        setup: 'In Settings, open Model Provider, add a provider and fill in these values.',
        start: 'Add the model you want, start a chat and say hi.',
        type: 'Provider type',
        address: 'API host',
        key: 'API key'
      },
      ccs: {
        about: 'Import your settings',
        install: 'Download it from the GitHub releases page and open it once.',
        setup: 'Click Import to CCS, then choose a client or transport if prompted. Composite groups offer Claude Code, Codex CLI (HTTP) and Gemini CLI.',
        start: 'Enable the imported profile in CC Switch, then open your client.',
        open: 'Open',
        openValue: 'API Keys',
        press: 'Click',
        pressValue: 'Import to CCS',
        choose: 'Confirm',
        chooseValue: 'Let the browser open CC Switch'
      }
    },
    faq: {
      artAlt: 'A waving cat standing on alien dunes',
      title: 'Common questions',
      group: {
        q: 'Which group should my key use?',
        a: 'It depends on your tool: a Claude group for Claude Code, an OpenAI group for Codex, a Gemini group for Gemini CLI. Picked the wrong one? Click the group in the key list to change it.'
      },
      topUp: {
        q: 'How do I top up?',
        a: 'Sign in, open "Redeem" and enter a code. If the sidebar has a recharge page, you can pay online too.'
      },
      lostKey: {
        q: 'What if I did not save my key?',
        a: 'You can copy it again from "API Keys" at any time. If someone else may have seen it, delete it and create a new one.'
      },
      invalidKey: {
        q: 'Why do I get Invalid API key (401)?',
        a: 'Check that the key is complete and has no extra spaces. Then check that the endpoint is this site and the key has not been disabled or deleted.'
      },
      balance: {
        q: 'Why do I get Insufficient account balance (403)?',
        a: 'Your balance has run out. Top up to continue. If the message mentions a missing subscription, subscribe to that group or switch to a pay-as-you-go group.'
      },
      busy: {
        q: 'Why do I get No available accounts (503)?',
        a: 'No account in this group is free right now. Try again shortly, or switch the key to another group.'
      },
      limit: {
        q: 'Why do I get 429, too many requests?',
        a: 'Either requests were sent too quickly or the quota set on the key is used up. Wait a minute and retry, then check the quota in "API Keys".'
      },
      reopen: {
        q: 'It worked yesterday but not in a new terminal. Why?',
        a: 'Settings typed into a terminal disappear when the window closes. Open "Use Key" in the console and save the configuration to the file it names.'
      },
      usage: {
        q: 'Where can I see what I spent?',
        a: 'Open "Usage". Each request shows its model, tokens and cost.'
      },
      mail: {
        q: 'No verification or password reset email?',
        a: 'Check your spam folder and the address you entered. If both look right, wait a moment and send it again.'
      }
    },
    end: { title1: 'The station is open,', title2: 'come on in' },
    pass: {
      title: 'Boarding pass',
      newcomer: 'New passenger',
      route: 'Route',
      routeValue: 'Ground → Station',
      date: 'Boarding date',
      stamp: 'CLEARED'
    }
  }
}
