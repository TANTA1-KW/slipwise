import { createApp, h } from 'vue';
import { fetchHealth } from '../../src/utils/api.js';

const App = {
  async mounted() {
    const status = await fetchHealth();
    console.log('Backend health:', status);
  },
  render() {
    return h('main', { style: 'font-family: system-ui; padding: 2rem;' }, [
      h('h1', 'Slipwise Dashboard'),
      h('p', 'Modular Monolith (Go + Vue 3 Multi-App)')
    ]);
  }
};

createApp(App).mount('#app');
