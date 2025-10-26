const { Sequelize } = require('sequelize');

const databaseUrl = process.env.DATABASE_URL ||
  'postgres://postgres:postgres@postgres:5432/benchmark';

const sequelize = new Sequelize(databaseUrl, {
  dialect: 'postgres',
  pool: {
    max: 20,
    min: 5,
    acquire: 30000,
    idle: 10000
  },
  logging: false,
  define: {
    timestamps: true,
    underscored: false,
    freezeTableName: true
  }
});

module.exports = sequelize;
