import React from 'react';
import { Routes, Route } from 'react-router-dom';
import {
  ActionIcon,
  Anchor,
  AppShell,
  Burger,
  Flex,
  Menu,
  Space,
  Title,
  useComputedColorScheme,
  useMantineColorScheme,
  useMantineTheme,
} from '@mantine/core';
import { IconBrightness, IconUserCircle } from '@tabler/icons-react';
import { useDisclosure } from '@mantine/hooks';
import { Home } from '../Home';

export const App = () => {
  const [opened, { toggle }] = useDisclosure();
  const theme = useMantineTheme();

  const { toggleColorScheme } = useMantineColorScheme();
  const computedColorScheme = useComputedColorScheme('light', {
    getInitialValueInEffect: true,
  });

  return (
    <div>
      <AppShell padding="md" header={{ height: 64 }}>
        <AppShell.Header p="md">
          <div
            style={{ display: 'flex', alignItems: 'center', height: '100%' }}
          >
            <Flex
              align="center"
              direction="row"
              wrap="wrap"
              style={{ width: '100%' }}
            >
              <Anchor href="/#/">
                <Title order={3}>Roli</Title>
              </Anchor>

              <Space style={{ flex: 1 }} w="sm" />

              <Menu shadow="md" width={200}>
                <Menu.Target>
                  <ActionIcon
                    styles={{
                      root: {
                        backgroundColor: 'transparent',
                      },
                    }}
                  >
                    <IconUserCircle strokeWidth={1} size={24} />
                  </ActionIcon>
                </Menu.Target>

                <Menu.Dropdown>
                  <Menu.Item
                    leftSection={<IconBrightness strokeWidth={1} size={14} />}
                    onClick={() => toggleColorScheme()}
                  >
                    Toggle dark mode
                  </Menu.Item>
                </Menu.Dropdown>
              </Menu>
            </Flex>
          </div>
        </AppShell.Header>
        <AppShell.Main display="flex">
          <Routes>
            <Route index element={<Home />} />
          </Routes>
        </AppShell.Main>
      </AppShell>
    </div>
  );
};
