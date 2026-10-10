// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

test.beforeEach(async ({ page }) => {
  await page.goto('/signup');
  await syncLV(page);
});

test('changes preserve malformed text and defer untouched errors', async ({ page }) => {
  await page.locator('#signup [name="name"]').fill('Ada');
  await syncLV(page);
  await expect(page.locator('#email-error')).toBeEmpty();
  await page.locator('#signup [name="age"]').fill('thirty');
  await syncLV(page);
  await expect(page.locator('#age-error')).toHaveText('must be a whole number');
  await page.locator('#signup [name="name"]').fill('Ada Lovelace');
  await syncLV(page);
  await expect(page.locator('#signup [name="age"]')).toHaveValue('thirty');
  await page.getByRole('button', { name: 'Sign up', exact: true }).click();
  await syncLV(page);
  await expect(page.locator('#email-error')).toHaveText('is required');
  await expect(page.locator('#agree-error')).toHaveText('must be selected');
  await expect(page.locator('#saved')).toBeEmpty();
});

test('submit validates a trimmed name, saves, and clears the form', async ({ page }) => {
  await page.locator('#signup [name="name"]').fill('  Al  ');
  await page.locator('#signup [name="email"]').fill('ada@example.com');
  await page.locator('#signup [name="age"]').fill('30');
  await page.getByLabel('I agree').check();
  await syncLV(page);
  await page.getByRole('button', { name: 'Sign up', exact: true }).click();
  await syncLV(page);
  await expect(page.locator('#name-error')).toHaveText('must have at least 3 characters');
  await expect(page.locator('#signup [name="name"]')).toHaveValue('Al');
  await expect(page.locator('#saved')).toBeEmpty();
  await page.locator('#signup [name="name"]').fill('  Ada  ');
  await syncLV(page);
  await page.getByRole('button', { name: 'Sign up', exact: true }).click();
  await syncLV(page);
  await expect(page.locator('#saved')).toHaveText('Ada <ada@example.com>');
  for (const name of ['name', 'email', 'age', 'nickname']) {
    await expect(page.locator(`#signup [name="${name}"]`)).toHaveValue('');
  }
  await expect(page.getByLabel('I agree')).not.toBeChecked();
  await expect(page.locator('#signup .error')).toHaveText(['', '', '', '']);
});

test('submit checks the trimmed name, not the typed one', async ({ page }) => {
  await page.locator('#signup [name="name"]').fill('   ');
  await syncLV(page);
  await expect(page.locator('#name-error')).toBeEmpty();
  await page.getByRole('button', { name: 'Sign up', exact: true }).click();
  await syncLV(page);
  await expect(page.locator('#name-error')).toHaveText('is required');
  await expect(page.locator('#signup [name="name"]')).toHaveValue('');
});

test('load seeds input texts and custom validation clears on correction', async ({ page }) => {
  await page.getByRole('button', { name: 'Load sample' }).click();
  await syncLV(page);
  await expect(page.locator('#signup [name="age"]')).toHaveValue('30');
  await expect(page.locator('#signup [name="name"]')).toHaveValue('Ada Lovelace');
  await page.locator('#signup [name="email"]').fill('banned@example.com');
  await syncLV(page);
  await expect(page.locator('#email-error')).toHaveText('is not allowed');
  await page.locator('#signup [name="email"]').fill('ada@example.com');
  await syncLV(page);
  await expect(page.locator('#email-error')).toBeEmpty();
});

test('load sample replaces an age after a parse failure', async ({ page }) => {
  await page.getByRole('button', { name: 'Load sample' }).click();
  await syncLV(page);
  await page.locator('#signup [name="age"]').fill('thirty');
  await syncLV(page);
  await expect(page.locator('#age-error')).toHaveText('must be a whole number');
  await page.getByRole('button', { name: 'Load sample' }).click();
  await syncLV(page);
  await expect(page.locator('#signup [name="age"]')).toHaveValue('30');
  await expect(page.locator('#age-error')).toBeEmpty();
});

test('checkbox groups and radios send selections and empty groups', async ({ page }) => {
  await page.getByRole('button', { name: 'Save preferences' }).click();
  await syncLV(page);
  await expect(page.locator('#colors-error')).toHaveText('must have at least one selected');
  await expect(page.locator('#finish-error')).toHaveText('must have at least one selected');
  await expect(page.locator('#shade-error')).toHaveText('is required');
  await page.getByLabel('Red', { exact: true }).check();
  await page.getByLabel('Blue', { exact: true }).check();
  await page.getByLabel('Matte', { exact: true }).check();
  await page.getByLabel('Dark', { exact: true }).check();
  await syncLV(page);
  await page.getByRole('button', { name: 'Save preferences' }).click();
  await syncLV(page);
  await expect(page.locator('#chosen')).toHaveText('red, blue; dark; matte');
  await page.getByLabel('Red', { exact: true }).uncheck();
  await page.getByLabel('Blue', { exact: true }).uncheck();
  await page.getByLabel('Matte', { exact: true }).uncheck();
  await syncLV(page);
  await expect(page.locator('#colors-error')).toHaveText('must have at least one selected');
  await expect(page.locator('#finish-error')).toHaveText('must have at least one selected');
  await expect(page.locator('#signup .error')).toHaveText(['', '', '', '']);
});

test('row forms keep separate text, errors, and saved titles', async ({ page }) => {
  const first = page.locator('#task-1');
  const second = page.locator('#task-2');
  await first.locator('input').fill('');
  await syncLV(page);
  await expect(first.locator('.error')).toHaveText('is required');
  await second.locator('input').fill('Ship the example');
  await second.getByRole('button', { name: 'Save task' }).click();
  await syncLV(page);
  await expect(second.locator('.title')).toHaveText('Ship the example');
  await expect(first.locator('input')).toHaveValue('');
  await expect(first.locator('.error')).toHaveText('is required');
  await first.getByRole('button', { name: 'Undo' }).click();
  await syncLV(page);
  await expect(first.locator('input')).toHaveValue('Read the guide');
  await expect(first.locator('.error')).toBeEmpty();
  await expect(second.locator('input')).toHaveValue('Ship the example');
});

test('name, email, age, and consent give feedback on correction', async ({ page }) => {
  await expect(page.locator('#signup .error')).toHaveText(['', '', '', '']);
  await page.locator('#signup [name="name"]').fill('Al');
  await expect(page.locator('#name-error')).toHaveText('must have at least 3 characters');
  await page.locator('#signup [name="name"]').fill('Alice');
  await expect(page.locator('#name-error')).toBeEmpty();
  await expect(page.locator('#email-error')).toBeEmpty();
  await page.locator('#signup [name="name"]').fill('');
  await expect(page.locator('#name-error')).toHaveText('is required');
  await page.locator('#signup [name="email"]').fill('wrong');
  await expect(page.locator('#email-error')).toHaveText('must be an email address');
  await page.locator('#signup [name="email"]').fill('ada@example.com');
  await expect(page.locator('#email-error')).toBeEmpty();
  await page.locator('#signup [name="age"]').fill('30');
  await syncLV(page);
  await page.locator('#signup [name="age"]').fill('thirty');
  await expect(page.locator('#age-error')).toHaveText('must be a whole number');
  await page.locator('#signup [name="name"]').fill('Ada');
  await syncLV(page);
  await expect(page.locator('#signup [name="age"]')).toHaveValue('thirty');
  await page.locator('#signup [name="age"]').fill('17');
  await expect(page.locator('#age-error')).toHaveText('must be at least 18');
  await page.locator('#signup [name="age"]').fill('30');
  await expect(page.locator('#age-error')).toBeEmpty();
  await page.locator('#signup [name="age"]').fill('');
  await expect(page.locator('#age-error')).toHaveText('is required');
  await page.getByLabel('I agree').check();
  await expect(page.locator('#agree-error')).toBeEmpty();
  await page.getByLabel('I agree').uncheck();
  await expect(page.locator('#agree-error')).toHaveText('must be selected');
});

test('both finishes and either shade remain selected after saving', async ({ page }) => {
  await page.getByLabel('Red', { exact: true }).check();
  await page.getByLabel('Gloss', { exact: true }).check();
  await page.getByLabel('Matte', { exact: true }).check();
  await page.getByLabel('Dark', { exact: true }).check();
  await syncLV(page);
  await page.getByRole('button', { name: 'Save preferences' }).click();
  await expect(page.locator('#chosen')).toHaveText('red; dark; gloss; matte');
  await page.getByLabel('Light', { exact: true }).check();
  await syncLV(page);
  await expect(page.getByLabel('Dark', { exact: true })).not.toBeChecked();
  await page.getByRole('button', { name: 'Save preferences' }).click();
  await expect(page.locator('#chosen')).toHaveText('red; light; gloss; matte');
  for (const label of ['Red', 'Gloss', 'Matte', 'Light']) {
    await expect(page.getByLabel(label, { exact: true })).toBeChecked();
  }
});

test('a nickname is optional and is cleared after saving', async ({ page }) => {
  for (const nickname of ['', 'Countess']) {
    await page.getByRole('button', { name: 'Load sample' }).click();
    await expect(page.locator('#signup [name="email"]')).toHaveValue('ada@example.com');
    await page.getByLabel('Nickname (optional)').fill(nickname);
    await page.getByLabel('I agree').check();
    await syncLV(page);
    await page.getByRole('button', { name: 'Sign up', exact: true }).click();
    await expect(page.locator('#saved')).toHaveText('Ada Lovelace <ada@example.com>');
    await expect(page.getByLabel('Nickname (optional)')).toHaveValue('');
    await expect(page.locator('#signup [name="name"]')).toHaveValue('');
  }
});
