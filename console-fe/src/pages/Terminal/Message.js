const Message = {
  /**
   * Create a data message frame
   * @param {string} content - base64 encoded data
   * @returns {string} JSON string
   */
  data(content) {
    return JSON.stringify({ type: 'data', content });
  },

  /**
   * Create a resize message frame
   * @param {number} cols - terminal columns
   * @param {number} rows - terminal rows
   * @returns {string} JSON string
   */
  resize(cols, rows) {
    return JSON.stringify({ type: 'resize', cols, rows });
  },
};

export default Message;
