import { createApp, h } from 'vue';

const Widget = {
  render() {
    return h('div', { style: 'font-family: system-ui; padding: 1rem;' }, 'Slipwise Embeddable Widget');
  }
};

createApp(Widget).mount('#widget');
