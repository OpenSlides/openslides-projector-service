export class ProjectorAssignmentCandidates extends HTMLElement {
  constructor() {
    super();
  }

  connectedCallback() {
    this.observer = new ResizeObserver(() => {
      this.updateGridColumnCount();
    });

    this.observer.observe(this);
  }

  disconnectedCallback() {
    this.observer.disconnect();
  }

  updateGridColumnCount() {
    const gridContainer = this.querySelector(`.assignment-candidates-grid-container`);
    const maxColumns = +gridContainer.style.getPropertyValue(`--max-columns`) || 2;
    for (let i = 0; i < maxColumns; i++) {
      gridContainer.style.setProperty(`--grid-column-count`, i + 1);

      if (this.offsetHeight >= gridContainer.offsetHeight) {
        return;
      }
    }
  }
}
